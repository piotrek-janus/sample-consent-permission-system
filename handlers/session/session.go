package session

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/sessions"
	"golang.org/x/oauth2"
)

const (
	SessionName          = "auth-session"
	sessionKeyToken      = "oauth_token"
	sessionKeyState      = "oauth_state"
	sessionKeyPKCE       = "pkce_verifier"
	sessionKeyUserClaims = "user_claims"
	sessionKeyIDToken    = "id_token"
)

// Manager handles session operations
type Manager struct {
	Store sessions.Store
}

// NewManager creates a new session manager
func NewManager(store sessions.Store) *Manager {
	return &Manager{Store: store}
}

// SaveState stores the OAuth state in the session for CSRF protection
func (m *Manager) SaveState(w http.ResponseWriter, r *http.Request, state string) error {
	session, err := m.Store.Get(r, SessionName)
	if err != nil {
		return fmt.Errorf("session error: %w", err)
	}
	session.Values[sessionKeyState] = state
	if err := session.Save(r, w); err != nil {
		return fmt.Errorf("failed to save session: %w", err)
	}
	return nil
}

// ValidateState validates the OAuth state from the session
func (m *Manager) ValidateState(r *http.Request, state string) (bool, error) {
	session, err := m.Store.Get(r, SessionName)
	if err != nil {
		return false, fmt.Errorf("session error: %w", err)
	}

	savedState, ok := session.Values[sessionKeyState].(string)
	if !ok || state != savedState {
		return false, nil
	}
	return true, nil
}

// ClearState removes the OAuth state from the session
func (m *Manager) ClearState(w http.ResponseWriter, r *http.Request) error {
	session, err := m.Store.Get(r, SessionName)
	if err != nil {
		return fmt.Errorf("session error: %w", err)
	}
	delete(session.Values, sessionKeyState)
	delete(session.Values, sessionKeyPKCE)
	return session.Save(r, w)
}

// SavePKCEVerifier stores the PKCE code verifier in the session
func (m *Manager) SavePKCEVerifier(w http.ResponseWriter, r *http.Request, verifier string) error {
	session, err := m.Store.Get(r, SessionName)
	if err != nil {
		return fmt.Errorf("session error: %w", err)
	}
	session.Values[sessionKeyPKCE] = verifier
	if err := session.Save(r, w); err != nil {
		return fmt.Errorf("failed to save session: %w", err)
	}
	return nil
}

// GetPKCEVerifier retrieves the PKCE code verifier from the session
func (m *Manager) GetPKCEVerifier(r *http.Request) (string, error) {
	session, err := m.Store.Get(r, SessionName)
	if err != nil {
		return "", fmt.Errorf("session error: %w", err)
	}

	verifier, ok := session.Values[sessionKeyPKCE].(string)
	if !ok {
		return "", fmt.Errorf("PKCE verifier not found in session")
	}
	return verifier, nil
}

// SaveToken stores the OAuth token in the session
func (m *Manager) SaveToken(w http.ResponseWriter, r *http.Request, token *oauth2.Token) error {
	return m.SaveTokenWithClaims(w, r, token, nil)
}

// SaveTokenWithClaims stores the OAuth token and user claims in the session
func (m *Manager) SaveTokenWithClaims(w http.ResponseWriter, r *http.Request, token *oauth2.Token, claims map[string]interface{}) error {
	session, err := m.Store.Get(r, SessionName)
	if err != nil {
		return fmt.Errorf("session error: %w", err)
	}

	tokenJSON, err := json.Marshal(token)
	if err != nil {
		return fmt.Errorf("failed to serialize token: %w", err)
	}

	session.Values[sessionKeyToken] = string(tokenJSON)
	delete(session.Values, sessionKeyState) // Clear state after successful auth

	// Store ID token for front-channel logout (id_token_hint)
	if idToken, ok := token.Extra("id_token").(string); ok && idToken != "" {
		session.Values[sessionKeyIDToken] = idToken
	}

	// Store user claims if provided
	if claims != nil {
		claimsJSON, err := json.Marshal(claims)
		if err != nil {
			return fmt.Errorf("failed to serialize claims: %w", err)
		}
		session.Values[sessionKeyUserClaims] = string(claimsJSON)
	}

	if err := session.Save(r, w); err != nil {
		return fmt.Errorf("failed to save session: %w", err)
	}
	return nil
}

// GetToken retrieves the OAuth token from the session
func (m *Manager) GetToken(r *http.Request) (*oauth2.Token, error) {
	session, err := m.Store.Get(r, SessionName)
	if err != nil {
		return nil, fmt.Errorf("session error: %w", err)
	}

	tokenJSON, ok := session.Values[sessionKeyToken].(string)
	if !ok || tokenJSON == "" {
		return nil, fmt.Errorf("no token in session")
	}

	var token oauth2.Token
	if err := json.Unmarshal([]byte(tokenJSON), &token); err != nil {
		return nil, fmt.Errorf("failed to deserialize token: %w", err)
	}

	return &token, nil
}

// GetUserClaims retrieves user claims from the session
func (m *Manager) GetUserClaims(r *http.Request) (map[string]interface{}, error) {
	session, err := m.Store.Get(r, SessionName)
	if err != nil {
		return nil, fmt.Errorf("session error: %w", err)
	}

	claimsJSON, ok := session.Values[sessionKeyUserClaims].(string)
	if !ok || claimsJSON == "" {
		return nil, fmt.Errorf("no user claims in session")
	}

	var claims map[string]interface{}
	if err := json.Unmarshal([]byte(claimsJSON), &claims); err != nil {
		return nil, fmt.Errorf("failed to deserialize claims: %w", err)
	}

	return claims, nil
}

// GetIDToken retrieves the ID token from the session (for front-channel logout)
func (m *Manager) GetIDToken(r *http.Request) (string, error) {
	session, err := m.Store.Get(r, SessionName)
	if err != nil {
		return "", fmt.Errorf("session error: %w", err)
	}

	idToken, ok := session.Values[sessionKeyIDToken].(string)
	if !ok || idToken == "" {
		return "", fmt.Errorf("no ID token in session")
	}
	return idToken, nil
}

// IsAuthenticated checks if the user has a valid session
func (m *Manager) IsAuthenticated(r *http.Request) bool {
	token, err := m.GetToken(r)
	if err != nil {
		return false
	}
	return token.Valid()
}

// ClearSession removes all session data
func (m *Manager) ClearSession(w http.ResponseWriter, r *http.Request) error {
	session, err := m.Store.Get(r, SessionName)
	if err != nil {
		return fmt.Errorf("session error: %w", err)
	}

	session.Values = make(map[interface{}]interface{})
	session.Options.MaxAge = -1

	return session.Save(r, w)
}
