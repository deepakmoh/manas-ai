package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/deepakmoh/manas-ai/services/api-gateway/internal/config"
	"github.com/deepakmoh/manas-ai/services/api-gateway/internal/handlers"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", "manas-api-gateway")
	slog.SetDefault(logger)

	cfg := config.Load()

	mux := http.NewServeMux()

	mux.HandleFunc("/health", handlers.HealthHandler)

	slog.Info("Starting API Gateway", "port", cfg.ServerPort)

	server := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	stop := make(chan os.Signal, 1)

	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	listener, err := net.Listen("tcp", server.Addr)

	if err != nil {
		slog.Error("API Gateway failed to listen", "error", err)
		os.Exit(1)
	}

	go func() {

		slog.Info("API Gateway listening",
			"address", listener.Addr().String(),
		)

		if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
			slog.Error("API Gateway failed to start", "error", err)
			os.Exit(1)
		}

	}()

	<-stop

	slog.Info("Shutdown signal received")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("API Gateway failed to shutdown", "error", err)

		if err := server.Close(); err != nil {
			slog.Error("Failed to force-close API Gateway", "error", err)
		}

		cancel()
		os.Exit(1)
	}

	slog.Info("API Gateway shut down successfully")

}
