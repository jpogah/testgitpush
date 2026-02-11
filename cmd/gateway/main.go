package main

import (
	"log"
	"net/http"

	"testgitpush/internal/config"
	"testgitpush/internal/server"
)

func main() {
	cfg := config.Load()

	handler := server.NewRouter()

	log.Printf("gateway listening on %s", cfg.HTTPAddr)
	if err := http.ListenAndServe(cfg.HTTPAddr, handler); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
