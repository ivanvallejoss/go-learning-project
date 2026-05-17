# Go Learning Path — Expense Parser to Production Webhook Receiver

A structured, block-by-block record of learning Go from first principles to a
deployable microservice. Each block introduces a specific layer of the language
and its ecosystem; the problem domain (an expense parser) stays constant so the
focus is always on *how* the code is written, not *what* it does.

> **A note on commit history.** The code in each block was written incrementally
> during a guided learning process and uploaded to this repository after
> completion for documentation purposes. The commit history does not reflect the
> chronological order of development — it reflects the documentation step.
> If you want to follow the actual learning path, the blocks below are the
> canonical sequence.

---

## What this repository is

Six blocks of progressively complex Go code, each targeting a concrete layer of
the language. The final block is a HTTP webhook receiver designed
to integrate (in a similar way) with [SmartExpense](https://github.com/ivanvallejoss/smartexpense),
a personal finance system built in Python/Django/ARQ. The microservice receives
Telegram webhook events, validates them, and publishes JSON payloads
to a Redis queue consumed by the Python worker pool.

## What this repository is not

Blocks 1–5 are **learning artifacts**. They compile, their tests pass, but they
are not deployed or production-hardened. The `final-project/` is the only block
intended for real use.

---

## The progression

| Block | Core concepts | Key artifact |
| --- | --- | --- |
| `block1/1a-parser` | Error handling, multiple return values, table-driven tests, benchmarks | CLI expense parser |
| `block1/1b-processor` | stdin processing, structs, batch statistics | Batch processor with min/max/sum report |
| `block2` | Packages, interfaces, constructors, `flag`, file separation by responsibility | `expense` package with `Formatter` interface |
| *(Block 3)* | Structured error types, `ErrorKind`, `Unwrap()`, `errors.As` | `ParseError` — see note below |
| `block4` | Goroutines, channels, `sync.WaitGroup`, pipeline pattern, worker pool | Concurrent parsing pipeline |
| `block5` | HTTP stdlib, dependency injection via struct, JSON struct tags, Redis integration | Single-file webhook receiver |
| `final-project` | `cmd/internal` layout, interface-based DI, middleware, `log/slog`, HTTP handler testing with mocks | Production-grade webhook microservice |

> **Note on Block 3.** The structured error system (`ParseError`, `ErrorKind`,
> `Unwrap()`) was designed and built during Block 3 but implemented directly on
> top of Block 2's codebase. There is no separate `block3/` directory — the code
> is fully visible in `block2/expense/errors.go`.

---

## Block highlights

### Block 1 — Fundamentals and Tooling

The starting point is a CLI parser that extracts an amount and description from
a free-text string (`"150.50 Lunch"` or `"Lunch 150.50"`). Small in scope, but
the decisions from day one are deliberate:

- Errors are values returned explicitly, never exceptions.
- Tests use the table-driven pattern (`[]struct{ ... }`) with `t.Run` for
  isolated subtests from the first file written.
- A benchmark (`BenchmarkParseExpense`) ships alongside the unit tests.

`block1/1b-processor` extends this into stdin batch processing: reads lines,
accumulates results, and produces a final report with totals, max, min, and
error count.

---

### Block 2 + 3 — Packages, Interfaces, and Structured Errors

The parser logic is extracted into a reusable `expense` package, split by
responsibility:

``` bash
expense/
├── expense.go     ← type, constructor, methods
├── parser.go      ← ParseExpense, getFloatAndPosition
├── formatter.go   ← Formatter interface, TextFormatter, CSVFormatter
└── errors.go      ← ErrorKind, ParseError
```

Two design decisions are worth noting:

**The `Formatter` interface** is the first use of Go's structural typing. Any
type with a `Format(Expense) string` method satisfies it — no explicit
declaration. The CLI processor programs against the interface, not against the
concrete types, selected at startup via a `--format` flag.

**`ParseError` as a structured error type** goes further than sentinel errors.
It carries a typed `Kind` (an `iota`-based enum), the original input string, and
a wrapped `Cause` error. Implementing `Unwrap()` makes it traversable by
`errors.As` through an arbitrarily deep wrapping chain. Tests verify not just
that an error occurred, but *which* kind and *on which* input.

```go
var p *ParseError
if !errors.As(err, &p) {
    t.Fatalf("expected *ParseError, got %T", err)
}
if p.Kind != ErrKindNoAmount {
    t.Fatalf("expected ErrKindNoAmount, got %v", p.Kind)
}
```

---

### Block 4 — Concurrency: Goroutines, Channels, and WaitGroup

The same `expense` package is now consumed by a concurrent pipeline. Three
stages communicate via unbuffered channels:

``` bash
[Producer goroutine]  →  lineaCh  →  [Worker pool]  →  resultCh  →  [Consumer / main]
  reads stdin              lines       parse expense      results       accumulates report
```

Key implementation details:

- The producer closes `lineaCh` on EOF, which terminates worker `range` loops
  automatically.
- A coordinator goroutine calls `wg.Wait()` then closes `resultCh` — this runs
  concurrently with the consumer so main is never blocked before the consumer
  loop starts.
- `numWorkers = 1` is intentional. The goal was to understand the pattern
  correctly before scaling it — the same structure supports N workers by
  changing one constant.

The pattern maps directly to the ARQ + Redis worker pool used in SmartExpense:
goroutines in memory instead of Python workers over a queue.

---

### Block 5 — HTTP + Redis

The expense parser is exposed as an HTTP endpoint for the first time. The
handler is a method on an `App` struct that holds the Redis client:

```go
type App struct {
    RedisClient *redis.Client
}

func (a *App) HandleWebhook(w http.ResponseWriter, r *http.Request) {
    // a.RedisClient is available without globals
}
```

The pipeline: `POST body → ParseExpense → json.Marshal → Redis LPUSH`. A
successful request pushes a JSON-encoded `Expense` to `arq:queue:default`,
the same queue consumed by the ARQ workers in SmartExpense.

---

### Final Project — Production-Grade Webhook Receiver

The culmination of all previous blocks. The structure follows Go project
conventions:

``` bash
final-project/
├── cmd/server/main.go          ← entry point: init only, no business logic
├── expense/                    ← domain package (parser, types, errors)
└── internal/
    ├── handler/
    │   ├── webhook.go          ← HTTP handler
    │   ├── health.go           ← /health endpoint
    │   └── webhook_test.go     ← handler tests with mock queue
    ├── middleware/
    │   └── logging.go          ← structured request logging
    └── queue/
        └── redis.go            ← Queue and Pinger interfaces + RedisQueue
```

#### Interface-based dependency injection

The handler depends on an interface, not on Redis:

```go
type Queue interface {
    Publish(ctx context.Context, payload []byte) error
}

type WebhookHandler struct {
    q Queue
}
```

`RedisQueue` satisfies `Queue`. In tests, `MockQueue` satisfies it instead.
No Redis instance needed to test the full HTTP handler path.

#### Handler tests with `httptest`

```go
mockQ := &MockQueue{PublishErr: tc.mockPublishErr}
handler := NewWebhookHandler(mockQ)

req := httptest.NewRequest(http.MethodPost, "/expense", strings.NewReader("Pizza 2000"))
rr := httptest.NewRecorder()
handler.HandleExpense(rr, req)

// verify status code, queue length, and exact payload
if string(mockQ.Payloads[0]) != `{"monto":2000,"descripcion":"Pizza"}` { ... }
```

Four cases covered: happy path, wrong HTTP method, unparseable body, Redis
failure.

#### Server startup with fail-fast guarantees

```go
// Ping Redis before binding the port
if err := rdb.Ping(ctx).Err(); err != nil {
    slog.Error("Redis unreachable", "error", err)
    os.Exit(1)
}

// Reserve the port separately — confirms availability before serving
ln, err := net.Listen("tcp", ":"+port)
srv.Serve(ln)
```

`ReadTimeout`, `WriteTimeout`, and `IdleTimeout` are configured explicitly.
`http.TimeoutHandler` wraps the mux as a second layer of protection.

#### The always-200 webhook pattern

The handler always responds `200 OK`, regardless of internal errors. Parse
failures and Redis errors are logged via `log/slog` but not surfaced to the
caller:

```go
// Telegram retries any non-200 response for 24 hours.
// Accept, enqueue, return 200. Errors are handled asynchronously.
func ResponderOk(w http.ResponseWriter) {
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(Response{Status: "ok"})
}
```

This is a domain decision, not a shortcut: Telegram's retry behavior makes
exposing internal errors to the webhook sender counterproductive for 24 hours.

---

## Running the final project

**Requirements:** Go 1.26.1, Redis running locally or via the connection string
below.

```bash
cd final-project

# With Redis on localhost:6379 (default)
go run ./cmd/server

# With a custom Redis URL
REDIS_URL=your-redis-url PORT=9090 go run ./cmd/server

# Tests (no Redis required — handler tests use a mock)
go test ./...
```

Once running:

```bash
# Send an expense
curl -X POST http://localhost:8080/expense -d "Pizza 2000"
# → {"status":"ok"}

# Check Redis
redis-cli LRANGE arq:queue:default 0 -1
# → 1) "{\"monto\":2000,\"descripcion\":\"Pizza\"}"

# Health check
curl http://localhost:8080/health
# → {"status":"ok","redis":"ok"}
```

---

## Connection to SmartExpense

The `final-project` is the prototype for the Go webhook receiver that will
replace the Python-based Telegram webhook endpoint in
[SmartExpense](https://github.com/ivanvallejoss/smartexpense). The integration
point is the Redis queue: this service pushes; the ARQ worker pool in
SmartExpense consumes.

A fork of this project (`smartexpense-api-gateway`) extends the architecture toward a
full API gateway, currently in active development [see the API Gateway project here](https://github.com/ivanvallejoss/smartexpense-api-gateway)

---

## What each block taught

| Block | The question it answered |
| --- | --- |
| 1 | How does Go handle errors without exceptions? |
| 2 | How do you write reusable packages? What are interfaces actually for? |
| 3 | How do you carry context through an error chain and inspect it programmatically? |
| 4 | How does Go's concurrency model work? How do channels replace locks? |
| 5 | How do you write an HTTP server without a framework? How do you inject dependencies without globals? |
| 6 | What does a production-ready Go service actually look like? |
