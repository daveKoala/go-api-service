package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"go-api-service/internal/routes"
)

// @title go-api-service
// @version 0.1.0
// @description Learning API service in Go.
// @BasePath /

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

	// Register application routes in one place.
	routes.Register(mux, routes.Config{
		HTTPClient:        client,
		PhotosUpstreamURL: upstreamURL,
	})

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
