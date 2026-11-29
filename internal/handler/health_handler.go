package handler

import (
	"encoding/json"
	"net/http"
)

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusOK)

	response := map[string]string{
		"status":  "ok",
		"message": "BiteFlow API is running",
	}

	json.NewEncoder(w).Encode(response)
}
