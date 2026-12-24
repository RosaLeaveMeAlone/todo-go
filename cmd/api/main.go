// Package main
package main

import (
	"log"
	"net/http"

	"github.com/RosaLeaveMeAlone/todo-app/internal/handler"
	"github.com/RosaLeaveMeAlone/todo-app/internal/server"
)

func main() {
	healthHandler := handler.NewHealthHandler()

	mux := http.NewServeMux()
	mux.Handle("GET /health", healthHandler)

	srv := server.New(":8080", mux)

	if err := srv.Start(); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
