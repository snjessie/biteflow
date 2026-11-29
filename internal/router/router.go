package router

import (
	"net/http"

	"github.com/snjessie/biteflow/internal/handler"
)

func NewRouter() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", handler.HealthHandler)
	
	return mux
}
