package api

import (
	"encoding/json"
	"net/http"
)

// RequireAuth is a middleware that checks if the user is authenticated
func (h *Server) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !h.Session.IsAuthenticated(r) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error": "Not authenticated",
			})
			return
		}
		next(w, r)
	}
}
