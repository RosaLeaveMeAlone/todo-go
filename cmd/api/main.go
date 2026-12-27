// Package main
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/RosaLeaveMeAlone/todo-app/internal/auth"
	"github.com/RosaLeaveMeAlone/todo-app/internal/config"
	"github.com/RosaLeaveMeAlone/todo-app/internal/handler"
	"github.com/RosaLeaveMeAlone/todo-app/internal/logger"
	"github.com/RosaLeaveMeAlone/todo-app/internal/middlewares"
	"github.com/RosaLeaveMeAlone/todo-app/internal/notification"
	"github.com/RosaLeaveMeAlone/todo-app/internal/repository/postgres"
	"github.com/RosaLeaveMeAlone/todo-app/internal/server"
	"github.com/RosaLeaveMeAlone/todo-app/internal/usecase"
	"github.com/RosaLeaveMeAlone/todo-app/internal/validator"
)

// maxRequestBody is generous for a JSON API: the largest payload here is a
// sign-up form.
const maxRequestBody = 1 << 20 // 1 MiB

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

	jwtManager, err := auth.NewJWTManager(cfg.JWTSecret, cfg.JWTTTL)
	if err != nil {
		log.Error("invalid jwt configuration", slog.Any("error", err))
		os.Exit(1)
	}

	// Adapters
	userRepo := postgres.NewUserRepository(pool)
	resetRepo := postgres.NewPasswordResetRepository(pool)
	taskRepo := postgres.NewTaskRepository(pool)
	notifier := notification.NewConsoleNotifier(log)

	// Application rules
	authUC := usecase.NewAuthUseCase(userRepo, resetRepo, jwtManager, notifier)
	taskUC := usecase.NewTaskUseCase(taskRepo)

	// HTTP
	validate := validator.New()
	healthHandler := handler.NewHealthHandler(log)
	authHandler := handler.NewAuthHandler(authUC, validate, log, cfg.JWTTTL)
	taskHandler := handler.NewTaskHandler(taskUC, validate, log)

	// Routes that need a valid token. Grouping them means a new endpoint is
	// protected by being registered here, instead of by remembering to wrap it.
	protected := http.NewServeMux()
	protected.Handle("GET /auth/me", authHandler.Authed(authHandler.Me))
	protected.Handle("POST /tasks", taskHandler.Authed(taskHandler.Create))
	protected.Handle("GET /tasks", taskHandler.Authed(taskHandler.List))
	protected.Handle("GET /tasks/{id}", taskHandler.Authed(taskHandler.Get))
	protected.Handle("PATCH /tasks/{id}", taskHandler.Authed(taskHandler.Update))
	protected.Handle("DELETE /tasks/{id}", taskHandler.Authed(taskHandler.Delete))

	mux := http.NewServeMux()
	mux.Handle("GET /health", healthHandler)
	mux.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
	mux.HandleFunc("POST /api/v1/auth/forgot-password", authHandler.ForgotPassword)
	mux.HandleFunc("POST /api/v1/auth/reset-password", authHandler.ResetPassword)
	mux.Handle("/api/v1/", http.StripPrefix("/api/v1",
		middlewares.Chain(protected, middlewares.RequireAuth(jwtManager, log)),
	))

	routes := middlewares.Chain(mux,
		middlewares.Logger(log),
		middlewares.Recovery(log),
		middlewares.MaxBodySize(maxRequestBody),
	)

	srv := server.New(":"+cfg.Port, routes, log)

	if err := srv.Start(); err != nil {
		log.Error("server failed", slog.Any("error", err))
		os.Exit(1)
	}
}
