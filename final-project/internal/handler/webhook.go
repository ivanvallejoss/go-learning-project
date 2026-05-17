package handler

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"github.com/ivanvallejoss/go-learning-project/expense"
	"github.com/ivanvallejoss/go-learning-project/internal/queue"
)

type Response struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

type WebhookHandler struct {
	q queue.Queue // Because of this we are depending on the interface and not on Redis
}

// struct CONSTRUCTOR requires SOMETHING that satisfies the Queue interface
func NewWebhookHandler(q queue.Queue) *WebhookHandler {
	return &WebhookHandler{q: q}
}

func (h *WebhookHandler) HandleExpense(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(Response{Status: "error", Error: "metodo no permitido"})
		return
	}

	bodyBytes, err := io.ReadAll(r.Body)
	defer r.Body.Close()
	if err != nil {
		slog.Error("Fallo al intentar leer el cuerpo del json recibido", slog.String("error", err.Error()))
		ResponderOk(w)
		return
	}

	gastoCrudo := string(bodyBytes)
	exp, err := expense.ParseExpense(gastoCrudo)
	if err != nil {
		slog.Error("Fallo al intentar parsear el gasto",
			slog.String("error", err.Error()),
			slog.String("payload", gastoCrudo),
		)
		ResponderOk(w)
		return
	}

	expenseJSON, err := json.Marshal(exp)
	if err != nil {
		slog.Error("Fallo al intentar convertir el objeto expense a JSON", slog.String("error", err.Error()))
		ResponderOk(w)
		return
	}

	err = h.q.Publish(r.Context(), expenseJSON)
	if err != nil {
		slog.Error("Fallo al intentar encolar el JSON de expense a la queue", slog.String("error", err.Error()))
		ResponderOk(w)
		return
	}

	slog.Info("Gasto encolado exitosamente", slog.Float64("monto", exp.Monto))
	ResponderOk(w)

}

// Aux Func to avoid repeting it in every "if err != nil ..."

// and we are always sending "ok" because that's what Telegram expects
func ResponderOk(w http.ResponseWriter) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(Response{Status: "ok"})
}
