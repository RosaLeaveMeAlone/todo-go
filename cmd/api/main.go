// Package main
package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/RosaLeaveMeAlone/todo-app/internal/handler"
	"github.com/RosaLeaveMeAlone/todo-app/internal/logger"
	"github.com/RosaLeaveMeAlone/todo-app/internal/server"
)

func main() {
	log := logger.New(os.Stdout)

	healthHandler := handler.NewHealthHandler(log)

	mux := http.NewServeMux()
	mux.Handle("GET /health", healthHandler)

	srv := server.New(":8080", mux, log)

	if err := srv.Start(); err != nil {
		log.Error("server failed", slog.Any("error", err))
		os.Exit(1)
	}
}
