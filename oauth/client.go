package oauth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
)

// UserAuthClient wraps oauth2.Config for user authentication
type UserAuthClient struct {
	Config *oauth2.Config
}

// NewUserAuthClient creates a new OAuth2 client for user authentication
func NewUserAuthClient(clientID, clientSecret, redirectURL, authURL, tokenURL, scopes string) *UserAuthClient {
	scopeList := strings.Split(scopes, " ")

	config := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Scopes:       scopeList,
		Endpoint: oauth2.Endpoint{
			AuthURL:  authURL,
			TokenURL: tokenURL,
		},
	}

	return &UserAuthClient{
		Config: config,
	}
}

// GetAuthURL generates the OAuth2 authorization URL
func (c *UserAuthClient) GetAuthURL(state string) string {
	return c.Config.AuthCodeURL(state, oauth2.AccessTypeOffline)
}

// ExchangeCode exchanges authorization code for tokens
func (c *UserAuthClient) ExchangeCode(ctx context.Context, code string, opts ...oauth2.AuthCodeOption) (*oauth2.Token, error) {
	return c.Config.Exchange(ctx, code, opts...)
}

// GenerateStateToken generates a random state token for CSRF protection
func GenerateStateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("failed to generate state token: %w", err)
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// Note: PKCE functions are provided by golang.org/x/oauth2:
// - oauth2.GenerateVerifier() - generates a PKCE code verifier
// - oauth2.S256ChallengeFromVerifier(verifier) - generates S256 challenge
// - oauth2.S256ChallengeOption(verifier) - AuthCodeOption for auth URL
// - oauth2.VerifierOption(verifier) - AuthCodeOption for token exchange

// ServiceClient wraps clientcredentials.Config for service-to-service auth
type ServiceClient struct {
	Config *clientcredentials.Config
}

// NewServiceClient creates a new OAuth2 client for service authentication
func NewServiceClient(clientID, clientSecret, tokenURL, scopes string) *ServiceClient {
	scopeList := strings.Split(scopes, " ")

	config := &clientcredentials.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		TokenURL:     tokenURL,
		Scopes:       scopeList,
	}

	return &ServiceClient{
		Config: config,
	}
}

// GetToken retrieves a client credentials token
func (c *ServiceClient) GetToken(ctx context.Context) (*oauth2.Token, error) {
	return c.Config.Token(ctx)
}

// GetHTTPClient returns an HTTP client with automatic token management
func (c *ServiceClient) GetHTTPClient(ctx context.Context) *http.Client {
	return c.Config.Client(ctx)
}
