package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/alpkeskin/gotoon"
)

// Response represents a standard API response
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

func main() {
	// Setup routes
	http.HandleFunc("/api/getJSON", getJSONHandler)
	http.HandleFunc("/api/getTOON", getTOONHandler)

	// Start server
	port := ":8080"
	fmt.Printf("Server starting on port %s\n", port)

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}

const rawJSONExamplePayload = `
{
	"users": [
		{
			"id": 1,
			"name": "Alice",
			"role": "admin"
		},
		{
			"id": 2,
			"name": "Bob",
			"role": "user"
		}
	]
}
`

var rawToonExamplePayload = map[string]interface{}{
	"users": []map[string]interface{}{
		{"id": 1, "name": "Alice", "role": "admin"},
		{"id": 2, "name": "Bob", "role": "user"},
	},
}

func getTOONExamplePayload() string {
	toonExamplePayload, err := gotoon.Encode(rawToonExamplePayload)
	if err != nil {
		log.Fatal(err)
	}
	return toonExamplePayload
}

var toonExamplePayload = getTOONExamplePayload()

func getJSONHandler(w http.ResponseWriter, r *http.Request) {
	response := Response{
		Success: true,
		Data:    rawJSONExamplePayload,
	}
	respondWithJSON(w, http.StatusOK, response)
}

func getTOONHandler(w http.ResponseWriter, r *http.Request) {
	response := Response{
		Success: true,
		Data:    toonExamplePayload,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// respondWithJSON sends a JSON response
func respondWithJSON(w http.ResponseWriter, statusCode int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("Error encoding JSON response: %v", err)
	}
}
