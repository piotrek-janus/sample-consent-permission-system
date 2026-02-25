package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// AuthOption configures the RequireAuth middleware
type AuthOption func(*authConfig)

type authConfig struct {
	requiredACR string
}

// WithACR requires the user's ID token to contain the specified acr claim value.
// If the claim is missing or doesn't match, the middleware returns HTTP 401 with
// a WWW-Authenticate header per RFC 9470 (Step-Up Authentication Challenge).
func WithACR(acr string) AuthOption {
	return func(c *authConfig) {
		c.requiredACR = acr
	}
}

// stepUpErrorResponse is returned when the user needs to authenticate at a higher level
type stepUpErrorResponse struct {
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
	ACRValues        string `json:"acr_values"`
}

// RequireAuth is a middleware that checks if the user is authenticated.
// It accepts optional AuthOption values to enforce additional requirements.
func (h *Server) RequireAuth(next http.HandlerFunc, opts ...AuthOption) http.HandlerFunc {
	cfg := &authConfig{}

	for _, opt := range opts {
		opt(cfg)
	}

	return func(w http.ResponseWriter, r *http.Request) {
		if !h.Session.IsAuthenticated(r) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error": "Not authenticated",
			})
			return
		}

		// RFC 9470: Check ACR if required
		if cfg.requiredACR != "" {
			claims, err := h.Session.GetUserClaims(r)
			if err != nil {
				log.Printf("Error getting claims for ACR check: %v", err)
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			currentACR, _ := claims["acr"].(string)
			if currentACR != cfg.requiredACR {
				userEmail, _ := claims["email"].(string)
				log.Printf("Step-up required for user %s: current acr=%q, required acr=%q", userEmail, currentACR, cfg.requiredACR)

				w.Header().Set("WWW-Authenticate",
					fmt.Sprintf(`Bearer error="insufficient_user_authentication", error_description="A different authentication level is required", acr_values="%s"`, cfg.requiredACR))
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(w).Encode(stepUpErrorResponse{
					Error:            "insufficient_user_authentication",
					ErrorDescription: "A different authentication level is required",
					ACRValues:        cfg.requiredACR,
				})
				return
			}
		}

		next(w, r)
	}
}
