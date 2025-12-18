package api

import (
	"encoding/json"
	"net/http"
)

// HandleUserInfo returns user information from the session
func (h *Server) HandleUserInfo(w http.ResponseWriter, r *http.Request) {
	token, err := h.Session.GetToken(r)
	if err != nil {
		http.Error(w, "Failed to get token", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"authenticated": true,
		"token_type":    token.TokenType,
		"expires_at":    token.Expiry,
		"valid":         token.Valid(),
	}

	// Add user claims if available
	if claims, err := h.Session.GetUserClaims(r); err == nil {
		response["user_claims"] = claims

		// Extract specific claims
		if sub, ok := claims["sub"].(string); ok {
			response["sub"] = sub
		}
		if firstName, ok := claims["first_name"].(string); ok {
			response["first_name"] = firstName
		}
		if lastName, ok := claims["last_name"].(string); ok {
			response["last_name"] = lastName
		}
	}

	// Add ID token if present
	if idToken := token.Extra("id_token"); idToken != nil {
		response["id_token_present"] = true
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
