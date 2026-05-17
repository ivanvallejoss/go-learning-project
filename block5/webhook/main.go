package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/ivanvallejoss/block5/expense"
	"github.com/redis/go-redis/v9"
)

// 1. Creamos el contenedor de dependencias
type App struct {
	RedisClient *redis.Client
}

type Response struct {
	Status  string           `json:"status"`
	Message string           `json:"message,omitempty"`
	Expense *expense.Expense `json:"expense,omitempty"`
}

// 2. El handler ahora es un MÉTODO de App.
// Sigue teniendo la firma exacta que pide Go, pero ahora tiene acceso a "a.RedisClient"
func (a *App) HandleWebhook(w http.ResponseWriter, r *http.Request) {
	// 1. Avisamos que vamos a responder con JSON
	w.Header().Set("Content-Type", "application/json")

	bodybites, err := io.ReadAll(r.Body)
	defer r.Body.Close()
	if err != nil {
		w.WriteHeader(http.StatusBadRequest) // 400
		json.NewEncoder(w).Encode(Response{Status: "error", Message: "no se pudo leer el body"})
		return
	}

	gastoCrudo := string(bodybites)
	exp, err := expense.ParseExpense(gastoCrudo)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest) // 400
		json.NewEncoder(w).Encode(Response{Status: "error", Message: "falla interna intentando Parsear el gasto"})
		return
	}

	expenseJSON, err := json.Marshal(exp)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Status: "error", Message: "falla al serializar JSON"})
		return
	}

	err = a.RedisClient.LPush(r.Context(), "arq:queue:default", expenseJSON).Err()
	// Chequeo de error
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError) // 500
		json.NewEncoder(w).Encode(Response{Status: "error", Message: "falla interna en Redis"})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(Response{Status: "ok", Expense: &exp})
}

func main() {
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "localhost:6379" // fallback local
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = ":8080"
	}

	// Inicializamos Redis en el main
	rdb := redis.NewClient(&redis.Options{Addr: redisURL})

	// Instanciamos nuestra App inyectándole la dependencia
	miApp := &App{RedisClient: rdb}

	// Le pasamos el método al router
	http.HandleFunc("/webhook", miApp.HandleWebhook)

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal(err)
	}
}
