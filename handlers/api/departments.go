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

type Department struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Categories []Category `json:"categories,omitempty"`
}

type Category struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type DepartmentsResponse struct {
	Departments []Department `json:"departments"`
	Total       int          `json:"total"`
}

type DepartmentPermission struct {
	CategoryID   string `json:"category_id"`
	CategoryName string `json:"category_name"`
	ChannelID    string `json:"channel_id"`
	ChannelName  string `json:"channel_name"`
	UserID       string `json:"user_id"`
	UserEmail    string `json:"user_email"`
	Permission   string `json:"permission"`
	ConsentID    string `json:"consent_id"`
}

type DepartmentPermissionsResponse struct {
	Permissions []DepartmentPermission `json:"permissions"`
	Total       int                    `json:"total"`
}

// HandleListDepartments returns the list of departments with their categories from SpiceDB
func (h *Server) HandleListDepartments(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	departments, err := h.getDepartmentsFromSpiceDB(ctx)
	if err != nil {
		log.Printf("Failed to list departments from SpiceDB: %v", err)
		http.Error(w, "Failed to fetch departments", http.StatusInternalServerError)
		return
	}

	deptResp := DepartmentsResponse{
		Departments: departments,
		Total:       len(departments),
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(deptResp); err != nil {
		log.Printf("Failed to encode response: %v", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// getDepartmentsFromSpiceDB retrieves all departments and their categories from SpiceDB
func (h *Server) getDepartmentsFromSpiceDB(ctx context.Context) ([]Department, error) {
	// Read all category-department relationships (owner relation)
	client, err := h.SpiceDBClient.ReadRelationships(ctx, &v1.ReadRelationshipsRequest{
		RelationshipFilter: &v1.RelationshipFilter{
			ResourceType:     "saga_internal_marketing_consent/category",
			OptionalRelation: "owner",
			OptionalSubjectFilter: &v1.SubjectFilter{
				SubjectType: "saga_internal_marketing_consent/department",
			},
		},
	})

	if err != nil {
		return nil, err
	}

	// Use maps to organize departments and their categories
	departmentMap := make(map[string]*Department)
	categoryMap := make(map[string]map[string]Category) // deptID -> categoryID -> Category

	// Receive all relationship responses
	for {
		resp, err := client.Recv()
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}

		if resp.Relationship != nil && resp.Relationship.Subject != nil {
			deptID := resp.Relationship.Subject.Object.ObjectId
			categoryID := resp.Relationship.Resource.ObjectId

			// Create department if not exists
			if _, exists := departmentMap[deptID]; !exists {
				departmentMap[deptID] = &Department{
					ID:         deptID,
					Name:       formatName(deptID),
					Categories: []Category{},
				}
				categoryMap[deptID] = make(map[string]Category)
			}

			// Add category to department
			if _, exists := categoryMap[deptID][categoryID]; !exists {
				category := Category{
					ID:   categoryID,
					Name: formatName(categoryID),
				}
				categoryMap[deptID][categoryID] = category
			}
		}
	}

	// Build final departments list with categories
	departments := make([]Department, 0, len(departmentMap))
	for deptID, dept := range departmentMap {
		categories := make([]Category, 0, len(categoryMap[deptID]))
		for _, cat := range categoryMap[deptID] {
			categories = append(categories, cat)
		}
		dept.Categories = categories
		departments = append(departments, *dept)
	}

	return departments, nil
}

// HandleGetDepartmentPermissions returns can_send permissions for a specific department
func (h *Server) HandleGetDepartmentPermissions(w http.ResponseWriter, r *http.Request) {
	// Extract department ID from path parameter
	// Expected format: /api/permissions/department/{departmentID}
	departmentID := strings.TrimPrefix(r.URL.Path, "/api/permissions/department/")
	if departmentID == "" {
		http.Error(w, "Department ID is required", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	permissions, err := h.getDepartmentPermissionsFromSpiceDB(ctx, departmentID)
	if err != nil {
		log.Printf("Failed to get department permissions from SpiceDB: %v", err)
		http.Error(w, "Failed to fetch department permissions", http.StatusInternalServerError)
		return
	}

	permResp := DepartmentPermissionsResponse{
		Permissions: permissions,
		Total:       len(permissions),
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(permResp); err != nil {
		log.Printf("Failed to encode response: %v", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// getDepartmentPermissionsFromSpiceDB retrieves all can_send permissions for a specific department
func (h *Server) getDepartmentPermissionsFromSpiceDB(ctx context.Context, departmentID string) ([]DepartmentPermission, error) {
	// Step 1: Use LookupResources to find all consents where department has can_send permission
	lookupClient, err := h.SpiceDBClient.LookupResources(ctx, &v1.LookupResourcesRequest{
		ResourceObjectType: "saga_internal_marketing_consent/consent",
		Permission:         "can_send",
		Subject: &v1.SubjectReference{
			Object: &v1.ObjectReference{
				ObjectType: "saga_internal_marketing_consent/department",
				ObjectId:   departmentID,
			},
		},
	})

	if err != nil {
		return nil, err
	}

	// Collect all consent IDs where department has can_send permission
	consentIDs := []string{}
	for {
		resp, err := lookupClient.Recv()
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}

		if resp.ResourceObjectId != "" {
			consentIDs = append(consentIDs, resp.ResourceObjectId)
		}
	}

	log.Printf("LookupResources returned %d consents for department %s", len(consentIDs), departmentID)
	if len(consentIDs) > 0 {
		log.Printf("Consent IDs: %v", consentIDs)
	}

	// Step 2: For each consent, get its relationships (category, channel, granters)
	permissions := []DepartmentPermission{}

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

		categoryID := ""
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
				case "category":
					categoryID = subjectID
				case "channel":
					channelID = subjectID
				case "granter":
					granters = append(granters, subjectID)
				}
			}
		}

		log.Printf("Consent %s: %d relationships, category=%s, channel=%s, %d granters",
			consentID, relationshipCount, categoryID, channelID, len(granters))

		// Create flattened permission entry for each granter
		for _, granter := range granters {
			permissions = append(permissions, DepartmentPermission{
				CategoryID:   categoryID,
				CategoryName: formatName(categoryID),
				ChannelID:    channelID,
				ChannelName:  formatName(channelID),
				UserID:       granter,
				UserEmail:    formatUserID(granter),
				Permission:   "can_send",
				ConsentID:    consentID,
			})
		}
	}

	log.Printf("Returning %d total permissions for department %s", len(permissions), departmentID)

	return permissions, nil
}

// formatUserID converts user ID back to email format (e.g., "p_janus600_at_gmail_com" -> "p.janus600@gmail.com")
func formatUserID(userID string) string {
	email := strings.ReplaceAll(userID, "_at_", "@")
	email = strings.ReplaceAll(email, "_", ".")
	return email
}

// formatName converts ID format to human-readable name (e.g., "pet_insurance" -> "Pet Insurance")
func formatName(id string) string {
	// Replace underscores with spaces
	name := strings.ReplaceAll(id, "_", " ")

	// Capitalize first letter of each word
	words := strings.Fields(name)
	for i, word := range words {
		if len(word) > 0 {
			words[i] = strings.ToUpper(word[:1]) + word[1:]
		}
	}

	return strings.Join(words, " ")
}
