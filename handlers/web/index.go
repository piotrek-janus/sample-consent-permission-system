package web

import (
	"fmt"
	"log"
	"net/http"
)

type IndexData struct {
	Title           string
	SpiceDBEndpoint string
	IsAuthenticated bool
	UserEmail       string
}

type ErrorData struct {
	Message string
	Code    int
	Details string
}

func (h *Server) HandleIndex(w http.ResponseWriter, r *http.Request) {
	title := "Merketing Consent"
	userEmail := ""
	isAuthenticated := h.Session.IsAuthenticated(r)

	// If authenticated, use user email as title
	if isAuthenticated {
		claims, err := h.Session.GetUserClaims(r)
		if err != nil {
			log.Printf("Failed to get user claims: %v", err)
			h.ErrorTemplate.Execute(w, ErrorData{
				Message: fmt.Sprintf("Error retrieving user claims: %v", err),
				Code:    http.StatusInternalServerError,
				Details: err.Error(),
			})
			return
		}

		if email, ok := claims["email"].(string); ok && email != "" {
			userEmail = email
		}
	}

	data := IndexData{
		Title:           title,
		SpiceDBEndpoint: h.Config.SpiceDBEndpoint,
		IsAuthenticated: isAuthenticated,
		UserEmail:       userEmail,
	}
	if err := h.IndexTemplate.Execute(w, data); err != nil {
		log.Printf("Template execution error: %v", err)

		h.ErrorTemplate.Execute(w, ErrorData{
			Message: fmt.Sprintf("Error retrieving user claims: %v", err),
			Code:    http.StatusInternalServerError,
			Details: err.Error(),
		})
	}
}
