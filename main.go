package main

import (
	"embed"
	"log"
	"net/http"

	"github.com/joho/godotenv"
	apihandlers "github.com/piotrek-janus/sample-consent-permission-system/handlers/api"
	"github.com/piotrek-janus/sample-consent-permission-system/config"
	"github.com/piotrek-janus/sample-consent-permission-system/utils"
)

//go:embed templates/*
var templateFS embed.FS

//go:embed static/*
var staticFS embed.FS

func main() {
	// Load .env file (if exists, ignore error if not found)
	_ = godotenv.Load()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Generate SSL certificates if needed
	if !cfg.ServerInsecure {
		if err := utils.GenerateCertificatesIfNeeded(); err != nil {
			log.Fatalf("Failed to generate certificates: %v", err)
		}
	}

	// Initialize all dependencies using samber/do
	app, err := InitializeApp(cfg, templateFS)
	if err != nil {
		log.Fatalf("Failed to initialize app: %v", err)
	}

	web := app.Web
	api := app.API

	log.Println("Application initialized successfully:")
	log.Println("  - OAuth2 user auth client (Authorization Code)")
	log.Println("  - OAuth2 service client (Client Credentials)")
	log.Println("  - Session management enabled")
	log.Println("  - SpiceDB client initialized successfully")
	log.Println("  - CIAM identity system client initialized successfully")

	http.Handle("/static/", http.FileServer(http.FS(staticFS)))

	http.HandleFunc("/", web.HandleIndex)
	http.HandleFunc("/login", web.HandleLogin)
	http.HandleFunc("/callback", web.HandleCallback)
	http.HandleFunc("/logout", web.HandleLogout)

	http.HandleFunc("/api/health", api.HandleHealth)
	http.HandleFunc("/api/userinfo", api.RequireAuth(api.HandleUserInfo))
	http.HandleFunc("/api/users", api.RequireAuth(api.HandleListUsers))
	http.HandleFunc("/api/departments", api.RequireAuth(api.HandleListDepartments))
	http.HandleFunc("/api/permissions/department/", api.RequireAuth(api.HandleGetDepartmentPermissions))
	http.HandleFunc("/api/permissions/category/", api.RequireAuth(api.HandleGetCategoryPermissions))
	http.HandleFunc("/api/permissions/user/", api.RequireAuth(api.HandleGetUserPermissions))
	http.HandleFunc("/api/permissions/me", api.RequireAuth(api.HandleGetCurrentUserPermissions))
	http.HandleFunc("/api/permissions/me/update", api.RequireAuth(api.HandleUpdatePermissions))
	http.HandleFunc("/api/schema", api.RequireAuth(api.HandleGetSchema))
	http.HandleFunc("/api/insurances/me", api.RequireAuth(api.HandleGetInsurances))
	http.HandleFunc("/api/insurances/cancel", api.RequireAuth(api.HandleCancelInsurance, apihandlers.WithACR(config.ACRHigh)))

	address := cfg.ServerHost + ":" + cfg.ServerPort
	log.Printf("Starting server on %s...", address)
	if cfg.ServerInsecure {
		if err := http.ListenAndServe(address, nil); err != nil {
			log.Fatalf("Server error: %v", err)
		}
		return
	}

	if err := http.ListenAndServeTLS(address, "server.crt", "server.key", nil); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
