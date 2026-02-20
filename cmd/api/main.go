package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"go-api-service/internal/photos"
)

// This executable starts the HTTP server.

const defaultAddr = ":8080"
const upstreamURL = "https://rovers.nebulum.one/api/v1/rovers/curiosity/photos"

// In a binary, package main + func main() is the application entrypoint.
func main() {
	// Read server address from env; fall back to :8080 for local development.
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = defaultAddr
	}

	// Create one reusable outbound HTTP client with an overall timeout.
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	// Create a request multiplexer (router) and register handlers.
	mux := http.NewServeMux()

	// Wire dependencies in main (the composition root).
	// main owns setup; photos focuses only on handler behavior.
	// Passing client/config in keeps the package testable and avoids import cycles.
	mux.Handle("/photos", photos.NewProxy(client, upstreamURL))

	// Configure the HTTP server and attach the mux.
	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Start serving requests.
	log.Printf("server listening on %s", addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}
}
