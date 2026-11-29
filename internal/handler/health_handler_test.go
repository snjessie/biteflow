package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)

	rc := httptest.NewRecorder()

	HealthHandler(rc, req)

	// Check HTTP status code
	if rc.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, rc.Code)
	}

	// check Content-Type header
	if rc.Header().Get("Content-Type") != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", rc.Header().Get("Content-Type"))
	}

	// Decode JSON response
	var response map[string]string

	err := json.NewDecoder(rc.Body).Decode(&response)
	
	if err != nil {
		t.Fatalf("Failed to decode JSON response: %v", err)
	}

	if response["status"] != "ok" {
		t.Errorf("Expected status 'ok', got '%s'", response["status"])
	}
} 
