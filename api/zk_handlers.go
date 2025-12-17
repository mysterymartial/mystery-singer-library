package api

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/zk"
)

var (
	// Challenge store (in production, use Redis or database)
	challengeStore = make(map[string]*ChallengeData)
)

// ChallengeData stores challenge information
type ChallengeData struct {
	Challenge []byte
	ExpiresAt time.Time
}

// ZKLoginRequest represents a ZK login request
type ZKLoginRequest struct {
	// User identifier (e.g., public key, address)
	UserID string `json:"user_id"`

	// Zero-knowledge proof
	Proof *zk.ZKProof `json:"proof"`

	// Challenge (from previous challenge request)
	Challenge string `json:"challenge"`
}

// ZKLoginResponse represents a ZK login response
type ZKLoginResponse struct {
	Success   bool   `json:"success"`
	Token     string `json:"token,omitempty"`      // JWT token for authenticated session
	ExpiresAt string `json:"expires_at,omitempty"` // Token expiration
	Message   string `json:"message,omitempty"`
}

// ZKChallengeRequest represents a challenge request
type ZKChallengeRequest struct {
	UserID string `json:"user_id"`
}

// ZKChallengeResponse represents a challenge response
type ZKChallengeResponse struct {
	Challenge string `json:"challenge"`
	ExpiresAt string `json:"expires_at"`
}

// ZKChallenge handles ZK login challenge generation
// Step 1: Client requests challenge
func (h *Handlers) ZKChallenge(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ZKChallengeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	if req.UserID == "" {
		http.Error(w, "user_id is required", http.StatusBadRequest)
		return
	}

	// Check if ZK is enabled
	if !zk.Enabled() {
		http.Error(w, "Zero-knowledge proofs are disabled (set ENABLE_ZK=true)", http.StatusServiceUnavailable)
		return
	}

	// Create ZK service
	zkService, err := zk.NewService()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create ZK service: %v", err), http.StatusInternalServerError)
		return
	}

	// Generate challenge
	challenge, err := zkService.GenerateChallenge()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to generate challenge: %v", err), http.StatusInternalServerError)
		return
	}

	// Store challenge (expires in 5 minutes)
	challengeStore[req.UserID] = &ChallengeData{
		Challenge: challenge,
		ExpiresAt: time.Now().Add(5 * time.Minute),
	}

	// Return challenge
	response := ZKChallengeResponse{
		Challenge: hex.EncodeToString(challenge),
		ExpiresAt: challengeStore[req.UserID].ExpiresAt.Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// ZKLogin handles ZK login with proof verification
// Step 2: Client sends proof, server verifies
func (h *Handlers) ZKLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ZKLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	if req.UserID == "" {
		http.Error(w, "user_id is required", http.StatusBadRequest)
		return
	}

	if req.Proof == nil {
		http.Error(w, "proof is required", http.StatusBadRequest)
		return
	}

	if req.Challenge == "" {
		http.Error(w, "challenge is required", http.StatusBadRequest)
		return
	}

	// Check if ZK is enabled
	if !zk.Enabled() {
		http.Error(w, "Zero-knowledge proofs are disabled (set ENABLE_ZK=true)", http.StatusServiceUnavailable)
		return
	}

	// Get stored challenge
	challengeData, exists := challengeStore[req.UserID]
	if !exists {
		http.Error(w, "challenge not found or expired", http.StatusBadRequest)
		return
	}

	// Check if challenge expired
	if time.Now().After(challengeData.ExpiresAt) {
		delete(challengeStore, req.UserID)
		http.Error(w, "challenge expired", http.StatusBadRequest)
		return
	}

	// Decode challenge
	challenge, err := hex.DecodeString(req.Challenge)
	if err != nil {
		http.Error(w, "invalid challenge format", http.StatusBadRequest)
		return
	}

	// Verify challenge matches
	if hex.EncodeToString(challengeData.Challenge) != req.Challenge {
		http.Error(w, "challenge mismatch", http.StatusBadRequest)
		return
	}

	// Create ZK service
	zkService, err := zk.NewService()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create ZK service: %v", err), http.StatusInternalServerError)
		return
	}

	// Verify proof
	valid, err := zkService.VerifyProof(req.Proof, challenge)
	if err != nil {
		http.Error(w, fmt.Sprintf("Proof verification failed: %v", err), http.StatusBadRequest)
		return
	}

	if !valid {
		http.Error(w, "Invalid proof", http.StatusUnauthorized)
		return
	}

	// Proof is valid - generate session token
	// In production, this would generate a JWT token
	// For now, return success
	token := generateSessionToken(req.UserID)

	// Clean up challenge
	delete(challengeStore, req.UserID)

	// Return success
	response := ZKLoginResponse{
		Success:   true,
		Token:     token,
		ExpiresAt: time.Now().Add(24 * time.Hour).Format(time.RFC3339),
		Message:   "Login successful",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// generateSessionToken generates a session token
// In production, this would use JWT with proper signing
func generateSessionToken(userID string) string {
	// Placeholder: in production, use JWT library
	// For now, return a simple token
	return fmt.Sprintf("zk_token_%s_%d", userID, time.Now().Unix())
}
