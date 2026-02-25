package handlers

import (
	"embed"
	"fmt"
	"text/template"

	acpclient "github.com/cloudentity/acp-client-go"
	"github.com/gorilla/sessions"
	"github.com/piotrek-janus/sample-consent-permission-system/config"
	"github.com/piotrek-janus/sample-consent-permission-system/oauth"
)

// Handlers holds all dependencies needed by HTTP handlers
type Handlers struct {
	UserAuthClient *oauth.UserAuthClient
	CIAMClient     *acpclient.Client
	Config         config.Config
	SessionStore   *sessions.FilesystemStore
	IndexTemplate  *template.Template
}

// New creates a new Handlers instance with all required dependencies
func New(
	userAuthClient *oauth.UserAuthClient,
	ciamClient *acpclient.Client,
	cfg config.Config,
	templateFS embed.FS,
) (*Handlers, error) {
	// Initialize session store
	sessionStore := sessions.NewFilesystemStore("", []byte(cfg.SessionSecret))
	sessionStore.MaxLength(0)
	sessionStore.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7, // 7 days
		HttpOnly: true,
		Secure:   false, // Set to true in production with HTTPS
		SameSite: 2,     // SameSiteLaxMode
	}

	// Parse templates
	indexTemplate, err := template.ParseFS(templateFS, "templates/index.html")
	if err != nil {
		return nil, fmt.Errorf("failed to parse templates: %w", err)
	}

	return &Handlers{
		UserAuthClient: userAuthClient,
		CIAMClient:     ciamClient,
		Config:         cfg,
		SessionStore:   sessionStore,
		IndexTemplate:  indexTemplate,
	}, nil
}
