package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	// Load environment variables from .env file
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Set up HTTP server and routes
	mux := http.NewServeMux()

	// Health check endpoint
	mux.HandleFunc("GET /health/live", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"alive"}`))
	})

	// Create the HTTP server
	server := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	// Log the server start message
	log.Printf("API server listing on: %s", port)

	// Start the server and handle errors
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}

}
