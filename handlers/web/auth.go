package web

import (
	"encoding/base64"
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/piotrek-janus/sample-consent-permission-system/oauth"
	"golang.org/x/oauth2"
)

// HandleLogin initiates the OAuth2 authorization code flow with PKCE
func (h *Server) HandleLogin(w http.ResponseWriter, r *http.Request) {
	state, err := oauth.GenerateStateToken()
	if err != nil {
		http.Error(w, "Failed to generate state token", http.StatusInternalServerError)
		return
	}

	// Generate PKCE verifier using library function
	verifier := oauth2.GenerateVerifier()

	// Store state and PKCE verifier in session for validation
	if err := h.Session.SaveState(w, r, state); err != nil {
		log.Printf("Failed to save state: %v", err)
		http.Error(w, "Session error", http.StatusInternalServerError)
		return
	}

	if err := h.Session.SavePKCEVerifier(w, r, verifier); err != nil {
		log.Printf("Failed to save PKCE verifier: %v", err)
		http.Error(w, "Session error", http.StatusInternalServerError)
		return
	}

	// Generate authorization URL with PKCE challenge using library function
	authURL := h.UserAuthClient.Config.AuthCodeURL(
		state,
		oauth2.S256ChallengeOption(verifier),
	)

	http.Redirect(w, r, authURL, http.StatusTemporaryRedirect)
}

// HandleCallback handles the OAuth2 callback
func (h *Server) HandleCallback(w http.ResponseWriter, r *http.Request) {
	// Verify state
	state := r.URL.Query().Get("state")
	valid, err := h.Session.ValidateState(r, state)
	if err != nil {
		log.Printf("State validation error: %v", err)
		http.Error(w, "Session error", http.StatusInternalServerError)
		return
	}
	if !valid {
		http.Error(w, "Invalid state parameter", http.StatusBadRequest)
		return
	}

	// Get authorization code
	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "No code in callback", http.StatusBadRequest)
		return
	}

	// Get PKCE verifier from session
	verifier, err := h.Session.GetPKCEVerifier(r)
	if err != nil {
		log.Printf("PKCE verifier error: %v", err)
		http.Error(w, "Session error", http.StatusInternalServerError)
		return
	}

	// Exchange code for token with PKCE verifier
	token, err := h.UserAuthClient.ExchangeCode(
		r.Context(),
		code,
		oauth2.VerifierOption(verifier),
	)
	if err != nil {
		log.Printf("Failed to exchange code: %v", err)
		http.Error(w, "Failed to exchange code for token", http.StatusInternalServerError)
		return
	}

	// Extract ID token claims
	var userClaims map[string]interface{}
	if idToken := token.Extra("id_token"); idToken != nil {
		if idTokenStr, ok := idToken.(string); ok {
			claims, err := parseIDToken(idTokenStr)
			if err != nil {
				log.Printf("Failed to parse ID token: %v", err)
			} else {
				userClaims = claims
				log.Printf("Extracted user claims: %v", claims)
			}
		}
	}

	// Store token and user claims in session
	if err := h.Session.SaveTokenWithClaims(w, r, token, userClaims); err != nil {
		log.Printf("Failed to save token: %v", err)
		http.Error(w, "Failed to save session", http.StatusInternalServerError)
		return
	}

	// Redirect to home page
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// parseIDToken extracts claims from a JWT ID token (without verification)
func parseIDToken(idToken string) (map[string]interface{}, error) {
	parts := strings.Split(idToken, ".")
	if len(parts) != 3 {
		return nil, nil
	}

	// Decode the payload (second part)
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, err
	}

	var claims map[string]interface{}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, err
	}

	return claims, nil
}

// HandleLogout handles user logout
func (h *Server) HandleLogout(w http.ResponseWriter, r *http.Request) {
	if err := h.Session.ClearSession(w, r); err != nil {
		log.Printf("Failed to clear session: %v", err)
	}

	// Redirect to home page
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
