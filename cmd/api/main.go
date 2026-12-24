// Package main
package main

import (
	"log"
	"net/http"
	"time"

	"github.com/RosaLeaveMeAlone/todo-app/internal/handler"
)

func main() {
	healthHandler := handler.NewHealthHandler()

	mux := http.NewServeMux()
	mux.Handle("GET /health", healthHandler)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("todo-app starting on :8080")

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
