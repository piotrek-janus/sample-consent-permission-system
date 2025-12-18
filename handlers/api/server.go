package api

import (
	"text/template"

	"github.com/authzed/authzed-go/v1"
	acpclient "github.com/cloudentity/acp-client-go"
	"github.com/piotrek-janus/sample-consent-permission-system/config"
	"github.com/piotrek-janus/sample-consent-permission-system/handlers/session"
	"github.com/piotrek-janus/sample-consent-permission-system/oauth"
)

// Server holds API handler dependencies
type Server struct {
	UserAuthClient *oauth.UserAuthClient
	Config         *config.Config
	Session        *session.Manager
	IndexTemplate  *template.Template
	CIAMClient     *acpclient.Client
	SpiceDBClient  *authzed.Client
}
