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

type User struct {
	ID       string `json:"id"`
	Email    string `json:"email,omitempty"`
	Username string `json:"username,omitempty"`
}

type UsersResponse struct {
	Users []User `json:"users"`
	Total int    `json:"total"`
}

// HandleListUsers returns the list of users from SpiceDB who have granted consents
func (h *Server) HandleListUsers(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	users, err := h.getUsersFromSpiceDB(ctx)
	if err != nil {
		log.Printf("Failed to list users from SpiceDB: %v", err)
		http.Error(w, "Failed to fetch users", http.StatusInternalServerError)
		return
	}

	usersResp := UsersResponse{
		Users: users,
		Total: len(users),
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(usersResp); err != nil {
		log.Printf("Failed to encode response: %v", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// getUsersFromSpiceDB retrieves all user resources from SpiceDB who have granted consents
func (h *Server) getUsersFromSpiceDB(ctx context.Context) ([]User, error) {
	// Read all consent relationships with granter relation to discover users
	client, err := h.SpiceDBClient.ReadRelationships(ctx, &v1.ReadRelationshipsRequest{
		RelationshipFilter: &v1.RelationshipFilter{
			ResourceType:     "saga_internal_marketing_consent/consent",
			OptionalRelation: "granter",
			OptionalSubjectFilter: &v1.SubjectFilter{
				SubjectType: "saga_internal_marketing_consent/user",
			},
		},
	})

	if err != nil {
		return nil, err
	}

	// Use a map to track unique users
	userMap := make(map[string]User)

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
			userID := resp.Relationship.Subject.Object.ObjectId

			// Convert sanitized ID back to readable format
			readableID := strings.ReplaceAll(userID, "_at_", "@")
			readableID = strings.ReplaceAll(readableID, "_", ".")

			// Determine if it's an email or username
			var email, username string
			if strings.Contains(readableID, "@") {
				email = readableID
			} else {
				username = readableID
			}

			userMap[userID] = User{
				ID:       userID,
				Email:    email,
				Username: username,
			}
		}
	}

	// Convert map to slice
	users := make([]User, 0, len(userMap))
	for _, user := range userMap {
		users = append(users, user)
	}

	return users, nil
}
