package api

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

// HandleGetSchema returns the SpiceDB schema
func (s *Server) HandleGetSchema(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Read the schema file
	schemaPath := "zed/schema.zed"
	schemaContent, err := os.ReadFile(schemaPath)
	if err != nil {
		log.Printf("Error reading schema file: %v", err)
		http.Error(w, "Failed to read schema file", http.StatusInternalServerError)
		return
	}

	// Return as JSON
	response := map[string]string{
		"schema": string(schemaContent),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
