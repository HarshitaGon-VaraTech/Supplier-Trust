package api

import (
	"net/http"
	"supplier-trust/engine/internal/health"
	"supplier-trust/engine/internal/security"
)

func NewRouter(token string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, health.Check())
	})
	return security.RequireToken(token, mux)
}
