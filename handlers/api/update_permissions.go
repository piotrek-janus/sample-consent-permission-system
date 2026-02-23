package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"

	v1 "github.com/authzed/authzed-go/proto/authzed/api/v1"
)

// UpdatePermissionsRequest represents the request body for updating permissions
type UpdatePermissionsRequest struct {
	Consents map[string]bool `json:"consents"` // consent_id -> granted (true) or revoked (false)
}

// UpdatePermissionsResponse represents the response after updating permissions
type UpdatePermissionsResponse struct {
	Success      bool     `json:"success"`
	TotalUpdated int      `json:"total_updated"`
	GrantedCount int      `json:"granted_count"`
	RevokedCount int      `json:"revoked_count"`
	Errors       []string `json:"errors,omitempty"`
}

// HandleUpdatePermissions allows a logged-in user to update their own consent permissions
func (s *Server) HandleUpdatePermissions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get user email from session
	claims, err := s.Session.GetUserClaims(r)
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

	// Parse request body
	var req UpdatePermissionsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Error decoding request: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if len(req.Consents) == 0 {
		http.Error(w, "No consents provided", http.StatusBadRequest)
		return
	}

	ctx := context.Background()
	var updates []*v1.RelationshipUpdate
	var errors []string
	grantedCount := 0
	revokedCount := 0

	// Build relationship updates
	for consentID, granted := range req.Consents {
		if consentID == "" {
			errors = append(errors, "Empty consent ID provided")
			continue
		}

		// Create the relationship
		relationship := &v1.Relationship{
			Resource: &v1.ObjectReference{
				ObjectType: "saga_internal_marketing_consent/consent",
				ObjectId:   consentID,
			},
			Relation: "granter",
			Subject: &v1.SubjectReference{
				Object: &v1.ObjectReference{
					ObjectType: "saga_internal_marketing_consent/user",
					ObjectId:   sanitizedUserID,
				},
			},
		}

		// Determine operation: CREATE (grant) or DELETE (revoke)
		var operation v1.RelationshipUpdate_Operation
		if granted {
			operation = v1.RelationshipUpdate_OPERATION_CREATE
			grantedCount++
		} else {
			operation = v1.RelationshipUpdate_OPERATION_DELETE
			revokedCount++
		}

		updates = append(updates, &v1.RelationshipUpdate{
			Operation:    operation,
			Relationship: relationship,
		})
	}

	// Write relationships to SpiceDB
	if len(updates) > 0 {
		_, err := s.SpiceDBClient.WriteRelationships(ctx, &v1.WriteRelationshipsRequest{
			Updates: updates,
		})
		if err != nil {
			log.Printf("Error writing relationships: %v", err)
			errors = append(errors, err.Error())

			response := UpdatePermissionsResponse{
				Success:      false,
				TotalUpdated: 0,
				GrantedCount: 0,
				RevokedCount: 0,
				Errors:       errors,
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(response)
			return
		}

		log.Printf("Successfully updated %d permissions for user %s (granted: %d, revoked: %d)",
			len(updates), userEmail, grantedCount, revokedCount)
	}

	response := UpdatePermissionsResponse{
		Success:      len(errors) == 0,
		TotalUpdated: len(updates),
		GrantedCount: grantedCount,
		RevokedCount: revokedCount,
		Errors:       errors,
	}

	w.Header().Set("Content-Type", "application/json")
	if len(errors) > 0 {
		w.WriteHeader(http.StatusPartialContent)
	}
	json.NewEncoder(w).Encode(response)
}
