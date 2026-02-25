package web

import (
	"encoding/base64"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/piotrek-janus/sample-consent-permission-system/config"
	"github.com/piotrek-janus/sample-consent-permission-system/oauth"
	"golang.org/x/oauth2"
)

// HandleLogin initiates the OAuth2 authorization code flow with PKCE.
// Supports step-up authentication via ?acr_values= query parameter (RFC 9470).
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

	// Build authorization URL options
	opts := []oauth2.AuthCodeOption{
		oauth2.S256ChallengeOption(verifier),
	}

	var acrValues string
	// Support step-up authentication: pass acr_values to the authorization server
	if acrValues = r.URL.Query().Get("acr_values"); acrValues == "" {
		acrValues = config.ACRLow
	}

	opts = append(opts, oauth2.SetAuthURLParam("acr_values", acrValues))
	log.Printf("Step-up authentication requested with acr_values=%s", acrValues)

	authURL := h.UserAuthClient.Config.AuthCodeURL(state, opts...)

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

	// Check if the authorization server returned an error
	if errCode := r.URL.Query().Get("error"); errCode != "" {
		errDesc := r.URL.Query().Get("error_description")
		errHint := r.URL.Query().Get("error_hint")
		log.Printf("Authorization server error: %s - %s (hint: %s)", errCode, errDesc, errHint)

		details := errDesc
		if errHint != "" {
			details = errDesc + "\n\nHint: " + errHint
		}

		h.ErrorTemplate.Execute(w, ErrorData{
			Title:   "Authorization Error",
			Message: "The authorization server returned an error. Please try again.",
			Code:    errCode,
			Details: details,
		})
		return
	}

	// Get authorization code
	code := r.URL.Query().Get("code")
	if code == "" {
		h.ErrorTemplate.Execute(w, ErrorData{
			Title:   "Authorization Error",
			Message: "No authorization code was received. Please try again.",
		})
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

	log.Printf("access_token: %s", token.AccessToken)
	log.Printf("id_token: %s", token.Extra("id_token"))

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

// HandleLogout performs OIDC front-channel logout (RP-Initiated Logout).
// It clears the local session and redirects to the OP's end_session_endpoint.
func (h *Server) HandleLogout(w http.ResponseWriter, r *http.Request) {
	// Retrieve ID token before clearing session (needed for id_token_hint)
	idToken, _ := h.Session.GetIDToken(r)

	if err := h.Session.ClearSession(w, r); err != nil {
		log.Printf("Failed to clear session: %v", err)
	}

	// If end_session_endpoint is configured, redirect to the OP for front-channel logout
	if h.Config.OAuth2EndSessionURL != "" {
		endSessionURL, err := url.Parse(h.Config.OAuth2EndSessionURL)
		if err != nil {
			log.Printf("Invalid end_session_endpoint URL: %v", err)
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		params := endSessionURL.Query()
		if idToken != "" {
			params.Set("id_token_hint", idToken)
		}
		params.Set("post_logout_redirect_uri", h.Config.OAuth2RedirectURL[:strings.LastIndex(h.Config.OAuth2RedirectURL, "/")+1])
		endSessionURL.RawQuery = params.Encode()

		http.Redirect(w, r, endSessionURL.String(), http.StatusSeeOther)
		return
	}

	// Fallback: no end_session_endpoint configured, just redirect home
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
