package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
)

// InvitationRequest represents the incoming validation request
type InvitationRequest struct {
	InvitationCode string `json:"invitation_code"`
}

// InvitationResponse represents the API response
type InvitationResponse struct {
	Valid   bool   `json:"valid"`
	Message string `json:"message,omitempty"`
	Code    string `json:"code,omitempty"`
}

// validCodes simulates a database of valid invitation codes
// In production, this would be replaced with actual database queries
var validCodes = map[string]struct {
	Valid   bool
	Message string
}{
	"INVITE2024":     {Valid: true, Message: "Code verified"},
	"EARLYBIRD":     {Valid: true, Message: "Code verified"},
	"LAUNCH":        {Valid: true, Message: "Code verified"},
}

// ValidateInvitation handles POST /api/invitation/validate
func ValidateInvitation(w http.ResponseWriter, r *http.Request) {
	// Only accept POST method
	if r.Method != http.MethodPost {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(InvitationResponse{
			Valid:   false,
			Message: "Method not allowed",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")

	// Parse request body
	var req InvitationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(InvitationResponse{
			Valid:   false,
			Message: "Invalid request body",
		})
		return
	}

	// Trim and normalize the invitation code
	code := strings.TrimSpace(strings.ToUpper(req.InvitationCode))

	// Empty code check
	if code == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(InvitationResponse{
			Valid:   false,
			Message: "Invitation code is required",
		})
		return
	}

	// Validate against known codes
	if info, exists := validCodes[code]; exists && info.Valid {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(InvitationResponse{
			Valid:   true,
			Message: info.Message,
			Code:    code,
		})
		return
	}

	// Invalid code
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(InvitationResponse{
		Valid:   false,
		Message: "This invitation code is invalid or has expired",
	})
}
