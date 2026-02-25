package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)


// Insurance represents a single insurance policy
type Insurance struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	Icon        string `json:"icon"`
	IconBg      string `json:"icon_bg"`
	PolicyNo    string `json:"policy_number"`
	Status      string `json:"status"`
	StartDate   string `json:"start_date"`
	RenewalDate string `json:"renewal_date"`
	Premium     string `json:"premium"`
	Cover       string `json:"cover"`
	Excess      string `json:"excess"`
	Provider    string `json:"provider"`
}

// InsurancesResponse contains a list of insurance policies
type InsurancesResponse struct {
	Insurances []Insurance `json:"insurances"`
	Total      int         `json:"total"`
}

// CancelInsuranceRequest represents the request body for cancelling an insurance
type CancelInsuranceRequest struct {
	ID string `json:"id"`
}

// CancelInsuranceResponse represents the response after cancelling
type CancelInsuranceResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// insuranceStore holds per-user insurance data in memory
var insuranceStore = struct {
	sync.RWMutex
	data map[string][]Insurance // userEmail -> policies
}{
	data: make(map[string][]Insurance),
}

// getOrInitInsurances returns the user's insurances, initializing with seed data on first access
func getOrInitInsurances(userEmail string) []Insurance {
	insuranceStore.RLock()
	policies, exists := insuranceStore.data[userEmail]
	insuranceStore.RUnlock()

	if exists {
		return policies
	}

	// Initialize with seed data
	policies = seedInsurances(userEmail)

	insuranceStore.Lock()
	// Double-check after acquiring write lock
	if existing, ok := insuranceStore.data[userEmail]; ok {
		insuranceStore.Unlock()
		return existing
	}
	insuranceStore.data[userEmail] = policies
	insuranceStore.Unlock()

	return policies
}

// seedInsurances creates the initial set of insurance policies for a user
func seedInsurances(userEmail string) []Insurance {
	nameHash := 0
	for _, c := range userEmail {
		nameHash += int(c)
	}

	now := time.Now()

	policies := []Insurance{
		{
			ID:          "ins_home_001",
			Type:        "Home Insurance",
			Icon:        "\U0001F3E0",
			IconBg:      "#e3f2fd",
			PolicyNo:    "HOM-2024-98712",
			Status:      "active",
			StartDate:   "2025-03-15",
			RenewalDate: "2026-03-15",
			Premium:     "\u00a342.50/month",
			Cover:       "Buildings & Contents",
			Excess:      "\u00a3250",
			Provider:    "Saga Home Insurance",
		},
		{
			ID:          "ins_motor_001",
			Type:        "Car Insurance",
			Icon:        "\U0001F697",
			IconBg:      "#f3e5f5",
			PolicyNo:    "MOT-2025-44301",
			Status:      "active",
			StartDate:   "2025-06-01",
			RenewalDate: "2026-06-01",
			Premium:     "\u00a338.75/month",
			Cover:       "Comprehensive",
			Excess:      "\u00a3150",
			Provider:    "Saga Motor Insurance",
		},
		{
			ID:          "ins_travel_001",
			Type:        "Travel Insurance",
			Icon:        "\u2708\uFE0F",
			IconBg:      "#e8f5e9",
			PolicyNo:    "TRV-2025-67230",
			Status:      "active",
			StartDate:   now.AddDate(-1, 0, 0).Format("2006-01-02"),
			RenewalDate: now.AddDate(0, 3, 0).Format("2006-01-02"),
			Premium:     "\u00a318.90/month",
			Cover:       "Annual Multi-Trip",
			Excess:      "\u00a375",
			Provider:    "Saga Travel Insurance",
		},
		{
			ID:          "ins_health_001",
			Type:        "Health Insurance",
			Icon:        "\u2764\uFE0F",
			IconBg:      "#fce4ec",
			PolicyNo:    "HLT-2024-15589",
			Status:      "pending",
			StartDate:   "2025-09-01",
			RenewalDate: "2026-09-01",
			Premium:     "\u00a389.00/month",
			Cover:       "Comprehensive Health",
			Excess:      "\u00a3100",
			Provider:    "Saga Health Insurance",
		},
	}

	// Vary policy numbers based on user
	suffix := nameHash % 900
	for i := range policies {
		parts := strings.Split(policies[i].PolicyNo, "-")
		if len(parts) == 3 {
			num := 10000 + suffix + i*1000
			policies[i].PolicyNo = fmt.Sprintf("%s-%s-%d", parts[0], parts[1], num)
		}
	}

	return policies
}

// HandleGetInsurances returns insurance policies for the currently authenticated user
func (h *Server) HandleGetInsurances(w http.ResponseWriter, r *http.Request) {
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

	insurances := getOrInitInsurances(userEmail)

	response := InsurancesResponse{
		Insurances: insurances,
		Total:      len(insurances),
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode response: %v", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// HandleCancelInsurance cancels an insurance policy for the currently authenticated user.
// Step-up authentication (acr=xyz) is enforced by the RequireAuth middleware.
func (h *Server) HandleCancelInsurance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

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

	var req CancelInsuranceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.ID == "" {
		http.Error(w, "Insurance ID is required", http.StatusBadRequest)
		return
	}

	// Get user's policies
	_ = getOrInitInsurances(userEmail) // ensure initialized

	insuranceStore.Lock()
	policies := insuranceStore.data[userEmail]
	found := false
	for i := range policies {
		if policies[i].ID == req.ID {
			if policies[i].Status == "cancelled" {
				insuranceStore.Unlock()
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(CancelInsuranceResponse{
					Success: false,
					Message: "Policy is already cancelled",
				})
				return
			}
			policies[i].Status = "cancelled"
			found = true
			log.Printf("Insurance %s cancelled for user %s", req.ID, userEmail)
			break
		}
	}
	insuranceStore.data[userEmail] = policies
	insuranceStore.Unlock()

	if !found {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(CancelInsuranceResponse{
			Success: false,
			Message: "Insurance policy not found",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(CancelInsuranceResponse{
		Success: true,
		Message: "Insurance policy has been cancelled",
	})
}
