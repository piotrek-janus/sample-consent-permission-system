package web

import (
	"embed"
	"fmt"
	"text/template"

	acpclient "github.com/cloudentity/acp-client-go"
	"github.com/piotrek-janus/sample-consent-permission-system/config"
	"github.com/piotrek-janus/sample-consent-permission-system/handlers/session"
	"github.com/piotrek-janus/sample-consent-permission-system/oauth"
)

// Server holds web handler dependencies
type Server struct {
	UserAuthClient *oauth.UserAuthClient
	Config         *config.Config
	Session        *session.Manager
	IndexTemplate  *template.Template
	ErrorTemplate  *template.Template
	CIAMClient     *acpclient.Client
}

// NewIndexTemplate parses the index template from the embedded filesystem
func NewIndexTemplate(templateFS embed.FS) (*template.Template, error) {
	indexTemplate, err := template.ParseFS(templateFS, "templates/index.html")
	if err != nil {
		return nil, fmt.Errorf("failed to parse templates: %w", err)
	}
	return indexTemplate, nil
}

func NewErrorTemplate(templateFS embed.FS) (*template.Template, error) {
	errorTemplate, err := template.ParseFS(templateFS, "templates/error.html")
	if err != nil {
		return nil, fmt.Errorf("failed to parse error template: %w", err)
	}
	return errorTemplate, nil
}
