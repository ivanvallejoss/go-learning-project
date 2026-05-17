package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type MockQueue struct {
	// En esta propiedad guardamos lo que el handler quiera encolar
	Payloads [][]byte

	// Para simular fallos en los tests
	PublishErr error
}

// Publish para cumplir con la interfaz Queue
func (m *MockQueue) Publish(ctx context.Context, payload []byte) error {
	// Si configuramos el test para que falle, devolvemos el error simulado
	if m.PublishErr != nil {
		return m.PublishErr
	}

	// Si no, guardamos el payload en nuestro slice para verificarlo despues
	m.Payloads = append(m.Payloads, payload)
	return nil
}

func TestHandleExpense(t *testing.T) {
	cases := []struct {
		// 1. Datos del caso
		name string

		// 2. Entradas (Lo que simula el cliente y la infraestructura)
		method         string // Para probar POST vs GET
		body           string // El payload crudo (ej: "Pizza 2000" o "invalido")
		mockPublishErr error  // Para inyectarle al Mock y simular que Redis se cayó

		// 3. Salidas Esperadas (Lo que verificamos con los `if`)
		expectedStatus   int    // ej: 200 o 405
		expectedQueueLen int    // ¿Cuántos mensajes deben haber quedado en el mock? (0 o 1)
		expectedPayload  string // El JSON exacto que esperamos encontrar en la cola
	}{
		{
			name:             "happy path",
			method:           http.MethodPost,
			body:             "Pizza 2000",
			mockPublishErr:   nil,
			expectedStatus:   200,
			expectedQueueLen: 1,
			expectedPayload:  `{"monto":2000,"descripcion":"Pizza"}`,
		},
		{
			name:             "metodo http incorrecto",
			method:           http.MethodGet,
			body:             "pizza 2000",
			mockPublishErr:   nil,
			expectedStatus:   405,
			expectedQueueLen: 0,
			expectedPayload:  ``,
		},
		{
			name:             "mensaje para parsear invalido",
			method:           http.MethodPost,
			body:             "Gasto sin numero",
			mockPublishErr:   nil,
			expectedStatus:   200,
			expectedQueueLen: 0,
			expectedPayload:  "",
		},
		{
			name:             "caida de Redis",
			method:           http.MethodPost,
			body:             "Pizza 2000",
			mockPublishErr:   errors.New("boom"),
			expectedStatus:   200,
			expectedQueueLen: 0,
			expectedPayload:  "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// 1. Instancias un Mock NUEVO por cada caso para que no se mezclen
			// y le inyectas el error simulado del caso actual
			mockQ := &MockQueue{PublishErr: tc.mockPublishErr}
			handler := NewWebhookHandler(mockQ)

			// 2. Armas el request usando tc.method y tc.body
			// ...
			body := strings.NewReader(tc.body)
			req := httptest.NewRequest(tc.method, "/expense", body)

			rr := httptest.NewRecorder()

			// 3. Ejecutas el handler
			// ...
			handler.HandleExpense(rr, req)

			// 4. Haces tus asserts (verificaciones)
			if rr.Code != tc.expectedStatus {
				t.Errorf("Se esperaba el status code: %d, se obtuvo: %d", tc.expectedStatus, rr.Code)
			}

			if len(mockQ.Payloads) != tc.expectedQueueLen {
				t.Errorf("Esperaba que la cola tuviera %d elementos, pero tiene %d", tc.expectedQueueLen, len(mockQ.Payloads))
			}

			if tc.expectedQueueLen > 0 {
				payloadObtenido := string(mockQ.Payloads[0])
				if tc.expectedPayload != payloadObtenido {
					t.Errorf("Se esperaba guardar el payload: %s, se guardo: %s", tc.expectedPayload, payloadObtenido)
				}
			}
		})
	}
}
