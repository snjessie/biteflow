package router

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRouter(t *testing.T) {
	r := NewRouter()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)

	rc := httptest.NewRecorder()

	r.ServeHTTP(rc, req)

	if rc.Code != http.StatusOK {
    	t.Errorf("Expected status code %d, got %d", http.StatusOK, rc.Code)
	}
}