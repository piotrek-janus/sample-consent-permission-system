package config

import (
	"net/url"

	"github.com/caarlos0/env/v11"
)

// ACR values for step-up authentication (RFC 9470)
const (
	ACRLow  = "urn:saga:acr:low"
	ACRHigh = "urn:saga:acr:high"
)

// Config holds all application configuration
type Config struct {
	SpiceDBEndpoint string `env:"SPICEDB_ENDPOINT,required"`
	SpiceDBToken    string `env:"SPICEDB_TOKEN,required"`
	ServerHost      string `env:"SERVER_HOST" envDefault:"localhost"`
	ServerPort      string `env:"SERVER_PORT" envDefault:"8080"`
	ServerInsecure  bool   `env:"SERVER_INSECURE" envDefault:"true"`
	SessionSecret   string `env:"SESSION_SECRET,required"`

	// OAuth2 User Authentication (Authorization Code Grant)
	OAuth2ClientID     string `env:"OAUTH2_CLIENT_ID,required"`
	OAuth2ClientSecret string `env:"OAUTH2_CLIENT_SECRET,required"`
	OAuth2RedirectURL  string `env:"OAUTH2_REDIRECT_URL" envDefault:"https://localhost:8080/callback"`
	OAuth2AuthURL          string `env:"OAUTH2_AUTH_URL,required"`
	OAuth2TokenURL         string `env:"OAUTH2_TOKEN_URL,required"`
	OAuth2EndSessionURL    string `env:"OAUTH2_END_SESSION_URL" envDefault:""`
	OAuth2Scopes           string `env:"OAUTH2_SCOPES" envDefault:"openid profile email"`

	// OAuth2 Service Integration (Client Credentials Grant)
	OAuth2CCClientID     string `env:"OAUTH2_CC_CLIENT_ID,required"`
	OAuth2CCClientSecret string `env:"OAUTH2_CC_CLIENT_SECRET,required"`
	OAuth2CCScopes       string `env:"OAUTH2_CC_SCOPES" envDefault:"identity"`

	// CIAM Identity Pool Configuration
	CIAMIssuerURL      *url.URL `env:"CIAM_ISSUER_URL,required"`
	CIAMIdentityPoolID string   `env:"CIAM_IDENTITY_POOL_ID,required"`
}

// Load reads configuration from environment variables
func Load() (Config, error) {
	cfg := Config{}
	if err := env.Parse(&cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
