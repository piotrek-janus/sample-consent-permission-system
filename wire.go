package main

import (
	"context"
	"crypto/tls"
	"embed"
	"fmt"
	"strings"
	"time"

	v1 "github.com/authzed/authzed-go/proto/authzed/api/v1"
	"github.com/authzed/authzed-go/v1"
	"github.com/authzed/grpcutil"
	acpclient "github.com/cloudentity/acp-client-go"
	"github.com/gorilla/sessions"
	"github.com/piotrek-janus/sample-consent-permission-system/config"
	apihandlers "github.com/piotrek-janus/sample-consent-permission-system/handlers/api"
	"github.com/piotrek-janus/sample-consent-permission-system/handlers/session"
	webhandlers "github.com/piotrek-janus/sample-consent-permission-system/handlers/web"
	"github.com/piotrek-janus/sample-consent-permission-system/oauth"
	"github.com/samber/do"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

func provideUserAuthClient(i *do.Injector) (*oauth.UserAuthClient, error) {
	cfg := do.MustInvoke[config.Config](i)
	return oauth.NewUserAuthClient(
		cfg.OAuth2ClientID,
		cfg.OAuth2ClientSecret,
		cfg.OAuth2RedirectURL,
		cfg.OAuth2AuthURL,
		cfg.OAuth2TokenURL,
		cfg.OAuth2Scopes,
	), nil
}

func provideSpiceDBClient(i *do.Injector) (*authzed.Client, error) {
	cfg := do.MustInvoke[config.Config](i)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Use TLS with system certificates
	transportCreds := credentials.NewTLS(&tls.Config{
		MinVersion: tls.VersionTLS12,
	})

	client, err := authzed.NewClient(
		cfg.SpiceDBEndpoint,
		grpcutil.WithBearerToken(cfg.SpiceDBToken),
		grpc.WithTransportCredentials(transportCreds),
	)
	if err != nil {
		return nil, err
	}

	// Test connection
	if _, err := client.ReadSchema(ctx, &v1.ReadSchemaRequest{}); err != nil {
		return nil, err
	}

	return client, nil
}

func provideCIAMClient(i *do.Injector) (*acpclient.Client, error) {
	cfg := do.MustInvoke[config.Config](i)
	client, err := acpclient.New(acpclient.Config{
		ClientID:     cfg.OAuth2CCClientID,
		ClientSecret: cfg.OAuth2CCClientSecret,
		AuthMethod:   acpclient.ClientSecretBasicAuthnMethod,
		IssuerURL:    cfg.CIAMIssuerURL,
		Scopes:       strings.Split(cfg.OAuth2CCScopes, " "),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create CIAM client: %w", err)
	}
	return &client, nil
}

func provideSessionStore(i *do.Injector) (sessions.Store, error) {
	cfg := do.MustInvoke[config.Config](i)
	sessionStore := sessions.NewFilesystemStore("", []byte(cfg.SessionSecret))
	sessionStore.MaxLength(0) // no limit on session data size
	sessionStore.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7, // 7 days
		HttpOnly: true,
		Secure:   false, // Set to true in production with HTTPS
		SameSite: 2,     // SameSiteLaxMode
	}
	return sessionStore, nil
}

func provideSessionManager(i *do.Injector) (*session.Manager, error) {
	sessionStore := do.MustInvoke[sessions.Store](i)
	return session.NewManager(sessionStore), nil
}

func provideWebHandlers(i *do.Injector) (*webhandlers.Server, error) {
	cfg := do.MustInvoke[config.Config](i)
	templateFS := do.MustInvoke[embed.FS](i)
	userAuthClient := do.MustInvoke[*oauth.UserAuthClient](i)
	sessionMgr := do.MustInvoke[*session.Manager](i)
	ciamClient := do.MustInvoke[*acpclient.Client](i)

	// Parse templates
	indexTemplate, err := webhandlers.NewIndexTemplate(templateFS)
	if err != nil {
		return nil, err
	}

	errorTemplate, err := webhandlers.NewErrorTemplate(templateFS)
	if err != nil {
		return nil, err
	}

	return &webhandlers.Server{
		UserAuthClient: userAuthClient,
		CIAMClient:     ciamClient,
		Config:         &cfg,
		Session:        sessionMgr,
		IndexTemplate:  indexTemplate,
		ErrorTemplate:  errorTemplate,
	}, nil
}

func provideAPIHandlers(i *do.Injector) (*apihandlers.Server, error) {
	cfg := do.MustInvoke[config.Config](i)
	sessionMgr := do.MustInvoke[*session.Manager](i)
	ciamClient := do.MustInvoke[*acpclient.Client](i)
	spiceDBClient := do.MustInvoke[*authzed.Client](i)

	return &apihandlers.Server{
		Config:        &cfg,
		Session:       sessionMgr,
		CIAMClient:    ciamClient,
		SpiceDBClient: spiceDBClient,
	}, nil
}

type AppHandlers struct {
	Web *webhandlers.Server
	API *apihandlers.Server
}

func provideAppHandlers(i *do.Injector) (*AppHandlers, error) {
	webH := do.MustInvoke[*webhandlers.Server](i)
	apiH := do.MustInvoke[*apihandlers.Server](i)

	return &AppHandlers{
		Web: webH,
		API: apiH,
	}, nil
}

// InitializeApp initializes all application dependencies using samber/do
func InitializeApp(cfg config.Config, templateFS embed.FS) (*AppHandlers, error) {
	injector := do.New()

	// Provide config and templateFS as singletons
	do.ProvideValue(injector, cfg)
	do.ProvideValue(injector, templateFS)

	// Register all providers
	do.Provide(injector, provideUserAuthClient)
	do.Provide(injector, provideSpiceDBClient)
	do.Provide(injector, provideCIAMClient)
	do.Provide(injector, provideSessionStore)
	do.Provide(injector, provideSessionManager)
	do.Provide(injector, provideWebHandlers)
	do.Provide(injector, provideAPIHandlers)
	do.Provide(injector, provideAppHandlers)

	// Invoke app handlers to initialize all dependencies
	h, err := do.Invoke[*AppHandlers](injector)
	if err != nil {
		return nil, err
	}

	return h, nil
}
