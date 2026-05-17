package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/ivanvallejoss/go-learning-project/internal/handler"
	"github.com/ivanvallejoss/go-learning-project/internal/middleware"
	"github.com/ivanvallejoss/go-learning-project/internal/queue"
	"github.com/redis/go-redis/v9"
)

func main() {
	// =========================================================================
	// 1. Configuración desde entorno
	// =========================================================================
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "localhost:6379"
	}

	queueName := os.Getenv("REDIS_QUEUE")
	if queueName == "" {
		queueName = "arq:queue:default"
	}

	// =========================================================================
	// 2. Inicialización de Redis (Fail Fast)
	// =========================================================================
	rdb := redis.NewClient(&redis.Options{Addr: redisURL})

	// Hacemos un Ping para asegurar que Redis está vivo ANTES de arrancar
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		slog.Error("Fallo crítico: No se pudo conectar a Redis", "error", err)
		os.Exit(1) // Apagamos el programa si no hay DB
	}

	// =========================================================================
	// 3. Construcción del grafo de dependencias
	// =========================================================================
	// Creamos la cola inyectando el cliente
	redisQueue := queue.NewRedisQueue(rdb, queueName)

	// Creamos el handler inyectando la cola (que cumple la interfaz Queue)
	webhookHandler := handler.NewWebhookHandler(redisQueue)
	healthHandler := handler.NewHealthHandler(redisQueue)

	// =========================================================================
	// 4. Registro de rutas con middleware
	// =========================================================================
	mux := http.NewServeMux()

	// Envolvemos nuestro método del handler con el middleware de logging
	expenseEndpoint := middleware.LoggingMiddleware(webhookHandler.HandleExpense)

	mux.HandleFunc("/expense", expenseEndpoint)
	mux.HandleFunc("/health", healthHandler.Check)

	muxConTimeout := http.TimeoutHandler(
		mux,
		3*time.Second,
		`{"status": "error", "message": "timeout interno del servidor"}`,
	)

	// =========================================================================
	// 5. Arranque del servidor con Socket manual y Timeouts lógicos
	// =========================================================================

	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		slog.Error("No se pudo reservar el puerto (¿está en uso?)", "error", err)
		os.Exit(1)
	}
	slog.Info("Puerto de red reservado con éxito", "puerto", port)

	srv := &http.Server{
		Handler:      muxConTimeout,     // Usamos el mux envuelto
		ReadTimeout:  5 * time.Second,   // Tiempo max para leer los bytes del request
		WriteTimeout: 10 * time.Second,  // Tiempo max para enviar la respuesta HTTP
		IdleTimeout:  120 * time.Second, // Mantiene vivas las conexiones TCP ociosas
	}

	slog.Info("Servidor HTTP levantado y listo para recibir tráfico")

	// D. Usamos Serve() pasándole el listener que ya abrimos arriba
	// Serve() bloquea igual que ListenAndServe, pero ya sabemos que la red está lista.
	if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
		slog.Error("Fallo crítico en tiempo de ejecución del servidor", "error", err)
		os.Exit(1)
	}
}
