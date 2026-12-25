// Package main
package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/RosaLeaveMeAlone/todo-app/internal/config"
	"github.com/RosaLeaveMeAlone/todo-app/internal/handler"
	"github.com/RosaLeaveMeAlone/todo-app/internal/logger"
	"github.com/RosaLeaveMeAlone/todo-app/internal/middlewares"
	"github.com/RosaLeaveMeAlone/todo-app/internal/server"
)

func main() {
	log := logger.New(os.Stdout)

	cfg := config.Load()

	healthHandler := handler.NewHealthHandler(log)

	mux := http.NewServeMux()
	mux.Handle("GET /health", healthHandler)

	routes := middlewares.Chain(mux,
		middlewares.Logger(log),
		middlewares.Recovery(log),
	)

	srv := server.New(":"+cfg.Port, routes, log)

	if err := srv.Start(); err != nil {
		log.Error("server failed", slog.Any("error", err))
		os.Exit(1)
	}
}
