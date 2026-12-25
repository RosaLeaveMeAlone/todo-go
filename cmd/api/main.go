// Package main
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/RosaLeaveMeAlone/todo-app/internal/config"
	"github.com/RosaLeaveMeAlone/todo-app/internal/handler"
	"github.com/RosaLeaveMeAlone/todo-app/internal/logger"
	"github.com/RosaLeaveMeAlone/todo-app/internal/middlewares"
	"github.com/RosaLeaveMeAlone/todo-app/internal/repository/postgres"
	"github.com/RosaLeaveMeAlone/todo-app/internal/server"
)

func main() {
	log := logger.New(os.Stdout)

	cfg, err := config.Load()
	if err != nil {
		log.Error("invalid configuration", slog.Any("error", err))
		os.Exit(1)
	}

	pool, err := postgres.NewPool(context.Background(), postgres.PoolConfig{
		URL:      cfg.DatabaseURL,
		MaxConns: cfg.DBMaxConns,
		MinConns: cfg.DBMinConns,
	})
	if err != nil {
		log.Error("could not connect to the database", slog.Any("error", err))
		os.Exit(1)
	}

	defer pool.Close()

	log.Info("database connection established")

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
