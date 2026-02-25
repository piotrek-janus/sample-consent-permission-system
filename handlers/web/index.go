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
	Title   string
	Message string
	Code    string
	Details string
}

func (h *Server) HandleIndex(w http.ResponseWriter, r *http.Request) {
	title := "MySaga"
	userEmail := ""
	isAuthenticated := h.Session.IsAuthenticated(r)

	if isAuthenticated {
		claims, err := h.Session.GetUserClaims(r)
		if err != nil {
			log.Printf("Failed to get user claims: %v", err)
			h.ErrorTemplate.Execute(w, ErrorData{
				Title:   "Session Error",
				Message: fmt.Sprintf("Error retrieving user claims: %v", err),
				Code:    "500",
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
			Title:   "Template Error",
			Message: fmt.Sprintf("Error rendering page: %v", err),
			Code:    "500",
			Details: err.Error(),
		})
	}
}
