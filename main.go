package main

import (
	"encoding/json"
	"log"
	"net/http"

	"agent-test/internal/handlers"
)

func pingHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func statusHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "ok",
		"service": "agent-test",
	})
}

func healthzHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func main() {
	// Health check endpoint
	http.HandleFunc("/ping", pingHandler)

	// Healthz endpoint
	http.HandleFunc("/healthz", healthzHandler)

	// Status endpoint
	http.HandleFunc("/api/status", statusHandler)

	// Invitation code validation endpoint
	http.HandleFunc("/api/invitation/validate", handlers.ValidateInvitation)

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
