package api

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	v1 "github.com/authzed/authzed-go/proto/authzed/api/v1"
)

type CategoryPermission struct {
	ChannelID   string `json:"channel_id"`
	ChannelName string `json:"channel_name"`
	UserID      string `json:"user_id"`
	UserEmail   string `json:"user_email"`
}

type CategoryPermissionsResponse struct {
	Permissions []CategoryPermission `json:"permissions"`
	Total       int                  `json:"total"`
}

// HandleGetCategoryPermissions returns can_send permissions for a specific category
func (h *Server) HandleGetCategoryPermissions(w http.ResponseWriter, r *http.Request) {
	// Extract category ID from path parameter
	// Expected format: /api/permissions/category/{categoryID}
	categoryID := strings.TrimPrefix(r.URL.Path, "/api/permissions/category/")
	if categoryID == "" {
		http.Error(w, "Category ID is required", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	permissions, err := h.getCategoryPermissionsFromSpiceDB(ctx, categoryID)
	if err != nil {
		log.Printf("Failed to get category permissions from SpiceDB: %v", err)
		http.Error(w, "Failed to fetch category permissions", http.StatusInternalServerError)
		return
	}

	permResp := CategoryPermissionsResponse{
		Permissions: permissions,
		Total:       len(permissions),
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(permResp); err != nil {
		log.Printf("Failed to encode response: %v", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// getCategoryPermissionsFromSpiceDB retrieves all can_send permissions for a specific category
func (h *Server) getCategoryPermissionsFromSpiceDB(ctx context.Context, categoryID string) ([]CategoryPermission, error) {
	// Step 1: Get all consents that have a relationship with this category
	consentsClient, err := h.SpiceDBClient.ReadRelationships(ctx, &v1.ReadRelationshipsRequest{
		RelationshipFilter: &v1.RelationshipFilter{
			ResourceType:     "saga_internal_marketing_consent/consent",
			OptionalRelation: "category",
			OptionalSubjectFilter: &v1.SubjectFilter{
				SubjectType:       "saga_internal_marketing_consent/category",
				OptionalSubjectId: categoryID,
			},
		},
	})

	if err != nil {
		return nil, err
	}

	// Collect all consent IDs for this category
	consentIDs := []string{}
	for {
		resp, err := consentsClient.Recv()
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}

		if resp.Relationship != nil {
			consentID := resp.Relationship.Resource.ObjectId
			consentIDs = append(consentIDs, consentID)
		}
	}

	log.Printf("ReadRelationships returned %d consents for category %s", len(consentIDs), categoryID)
	if len(consentIDs) > 0 {
		log.Printf("Consent IDs: %v", consentIDs)
	}

	// Step 2: For each consent, get its relationships (channel, granters)
	permissions := []CategoryPermission{}

	for _, consentID := range consentIDs {
		consentClient, err := h.SpiceDBClient.ReadRelationships(ctx, &v1.ReadRelationshipsRequest{
			RelationshipFilter: &v1.RelationshipFilter{
				ResourceType:       "saga_internal_marketing_consent/consent",
				OptionalResourceId: consentID,
			},
		})

		if err != nil {
			return nil, err
		}

		channelID := ""
		granters := []string{}
		relationshipCount := 0

		for {
			resp, err := consentClient.Recv()
			if err != nil {
				if err == io.EOF {
					break
				}
				return nil, err
			}

			if resp.Relationship != nil {
				relationshipCount++
				relation := resp.Relationship.Relation
				subjectID := resp.Relationship.Subject.Object.ObjectId

				switch relation {
				case "channel":
					channelID = subjectID
				case "granter":
					granters = append(granters, subjectID)
				}
			}
		}

		log.Printf("Consent %s: %d relationships, channel=%s, %d granters",
			consentID, relationshipCount, channelID, len(granters))

		// Create flattened permission entry for each granter
		for _, granter := range granters {
			permissions = append(permissions, CategoryPermission{
				ChannelID:   channelID,
				ChannelName: formatName(channelID),
				UserID:      granter,
				UserEmail:   formatUserID(granter),
			})
		}
	}

	log.Printf("Returning %d total permissions for category %s", len(permissions), categoryID)

	return permissions, nil
}
