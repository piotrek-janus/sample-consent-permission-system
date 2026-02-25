package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	v1 "github.com/authzed/authzed-go/proto/authzed/api/v1"
)

// Permission represents a single permission
type Permission struct {
	Relation   string `json:"relation"`
	Subject    string `json:"subject"`
	Resource   string `json:"resource"`
	Permission string `json:"permission"`
}

// PermissionsResponse contains a list of permissions
type PermissionsResponse struct {
	Permissions []*Permission `json:"permissions"`
	Total       int           `json:"total"`
}

// HandleGetUserPermissions returns permissions for a specific user identifier
func (h *Server) HandleGetUserPermissions(w http.ResponseWriter, r *http.Request) {
	// Extract user identifier from path parameter
	userID := strings.TrimPrefix(r.URL.Path, "/api/permissions/user/")
	if userID == "" {
		http.Error(w, "User identifier is required", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	perms, err := h.getUserPermissions(ctx, userID)
	if err != nil {
		log.Printf("Failed to get permissions for user %s: %v", userID, err)
		http.Error(w, "Failed to fetch permissions", http.StatusInternalServerError)
		return
	}

	response := PermissionsResponse{
		Permissions: perms,
		Total:       len(perms),
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode response: %v", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// CurrentUserPermissionsResponse represents the permissions map for the current user
type CurrentUserPermissionsResponse struct {
	Consents map[string]bool `json:"consents"` // consent_id -> granted (true/false)
}

// HandleGetCurrentUserPermissions returns permissions for the currently authenticated user
// in the same format as the update endpoint expects
func (h *Server) HandleGetCurrentUserPermissions(w http.ResponseWriter, r *http.Request) {
	// Get user email from session
	claims, err := h.Session.GetUserClaims(r)
	if err != nil {
		log.Printf("Error getting session: %v", err)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userEmail, ok := claims["email"].(string)
	if !ok || userEmail == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Sanitize user email for SpiceDB
	sanitizedUserID := strings.ReplaceAll(strings.ReplaceAll(userEmail, "@", "_at_"), ".", "_")

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	// Get all consents where this user is a granter
	filter := &v1.RelationshipFilter{
		ResourceType:     "saga_internal_marketing_consent/consent",
		OptionalRelation: "granter",
		OptionalSubjectFilter: &v1.SubjectFilter{
			SubjectType:       "saga_internal_marketing_consent/user",
			OptionalSubjectId: sanitizedUserID,
		},
	}

	stream, err := h.SpiceDBClient.ReadRelationships(ctx, &v1.ReadRelationshipsRequest{
		RelationshipFilter: filter,
		Consistency: &v1.Consistency{
			Requirement: &v1.Consistency_FullyConsistent{FullyConsistent: true},
		},
	})
	if err != nil {
		log.Printf("Error reading relationships: %v", err)
		http.Error(w, "Failed to fetch permissions", http.StatusInternalServerError)
		return
	}

	// Build consent map
	consents := make(map[string]bool)
	for {
		resp, err := stream.Recv()
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			log.Printf("Error receiving relationship: %v", err)
			http.Error(w, "Failed to fetch permissions", http.StatusInternalServerError)
			return
		}

		if resp.Relationship != nil && resp.Relationship.Resource != nil {
			consentID := resp.Relationship.Resource.ObjectId
			consents[consentID] = true
		}
	}

	response := CurrentUserPermissionsResponse{
		Consents: consents,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode response: %v", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// getUserPermissions retrieves permissions from SpiceDB for a given user identifier
func (h *Server) getUserPermissions(ctx context.Context, userID string) ([]*Permission, error) {
	// Sanitize userID to match SpiceDB's ObjectId pattern
	// Replace @ and . with underscores to make it valid
	sanitizedUserID := strings.ReplaceAll(userID, "@", "_at_")
	sanitizedUserID = strings.ReplaceAll(sanitizedUserID, ".", "_")

	subject := &v1.SubjectReference{
		Object: &v1.ObjectReference{
			ObjectType: "saga_internal_marketing_consent/user",
			ObjectId:   sanitizedUserID,
		},
	}

	// Lookup resources that the user has access to
	client, err := h.SpiceDBClient.LookupResources(ctx, &v1.LookupResourcesRequest{
		ResourceObjectType: "saga_internal_marketing_consent/consent",
		Permission:         "view",
		Subject:            subject,
	})

	if err != nil {
		return nil, err
	}

	var permissions []*Permission

	// Receive all resource responses
	for {
		resp, err := client.Recv()
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			return nil, err
		}
		

		if resp.ResourceObjectId != "" {
			permissions = append(permissions, &Permission{
				Subject:    userID,
				Resource:   resp.ResourceObjectId,
				Permission: "view",
				Relation:   "granter",
			})
		}
	}

	return permissions, nil
}
