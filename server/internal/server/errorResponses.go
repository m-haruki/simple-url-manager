package server

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/m-haruki/simple-url-manager/internal/openapi"
)

func writeBadRequestJSON(w http.ResponseWriter, _ *http.Request, err error) {
	writeJSONError(w, err.Error(), http.StatusBadRequest)
}

func writeJSONError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(openapi.Error{Message: &message}); err != nil {
		log.Printf("failed to write JSON error response: %v", err)
	}
}
