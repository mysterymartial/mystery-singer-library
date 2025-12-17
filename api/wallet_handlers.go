package api

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	_ "github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
	"github.com/mystery-singer/sui-walrus-seal-0g-signer/zk"
)

// SeedPhraseImportRequest represents a seed phrase import request
type SeedPhraseImportRequest struct {
	KeyID      string            `json:"key_id"`
	Mnemonic   string            `json:"mnemonic"`
	Passphrase string            `json:"passphrase,omitempty"` // Optional BIP39 passphrase
	Metadata   map[string]string `json:"metadata,omitempty"`
}

// SeedPhraseImportResponse represents a seed phrase import response
type SeedPhraseImportResponse struct {
	Success  bool                        `json:"success"`
	KeyPairs map[string]*KeyPairResponse `json:"key_pairs"` // chain -> key pair
	Message  string                      `json:"message,omitempty"`
}

// KeyPairResponse represents a key pair in API responses
type KeyPairResponse struct {
	KeyID     string            `json:"key_id"`
	PublicKey string            `json:"public_key"`
	Chain     string            `json:"chain,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
	Metadata  map[string]string `json:"metadata,omitempty"`
}

// ZKWalletCreateRequest represents a ZK wallet creation request
type ZKWalletCreateRequest struct {
	KeyID    string            `json:"key_id"`
	Secret   string            `json:"secret"` // ZK secret (hex encoded)
	Chain    string            `json:"chain"`  // Chain to create wallet for
	Metadata map[string]string `json:"metadata,omitempty"`
}

// ZKWalletCreateResponse represents a ZK wallet creation response
type ZKWalletCreateResponse struct {
	Success bool             `json:"success"`
	KeyPair *KeyPairResponse `json:"key_pair"`
	Message string           `json:"message,omitempty"`
}

// GoogleLoginRequest represents a Google login request
type GoogleLoginRequest struct {
	KeyID        string            `json:"key_id"`
	GoogleUserID string            `json:"google_user_id"` // Google user ID (from OAuth)
	Chain        string            `json:"chain"`          // Chain to create wallet for
	Metadata     map[string]string `json:"metadata,omitempty"`
}

// GoogleLoginResponse represents a Google login response
type GoogleLoginResponse struct {
	Success   bool             `json:"success"`
	KeyPair   *KeyPairResponse `json:"key_pair"`
	Token     string           `json:"token,omitempty"`      // Session token
	ExpiresAt string           `json:"expires_at,omitempty"` // Token expiration
	Message   string           `json:"message,omitempty"`
}

// ImportSeedPhrase handles seed phrase import
func (h *Handlers) ImportSeedPhrase(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req SeedPhraseImportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	if req.KeyID == "" {
		http.Error(w, "key_id is required", http.StatusBadRequest)
		return
	}

	if req.Mnemonic == "" {
		http.Error(w, "mnemonic is required", http.StatusBadRequest)
		return
	}

	// Import seed phrase
	enclave := h.kernel.GetEnclave()
	keyPairs, err := enclave.ImportSeedPhrase(req.KeyID, req.Mnemonic, req.Passphrase, req.Metadata)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to import seed phrase: %v", err), http.StatusBadRequest)
		return
	}

	// Convert to response format
	responseKeyPairs := make(map[string]*KeyPairResponse)
	for chain, keyPair := range keyPairs {
		responseKeyPairs[chain] = &KeyPairResponse{
			KeyID:     keyPair.ID,
			PublicKey: fmt.Sprintf("0x%x", keyPair.PublicKey),
			Chain:     chain,
			CreatedAt: keyPair.CreatedAt,
			Metadata:  keyPair.Metadata,
		}
	}

	response := SeedPhraseImportResponse{
		Success:  true,
		KeyPairs: responseKeyPairs,
		Message:  "Seed phrase imported successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// ZKWalletCreate handles ZK-based wallet creation
func (h *Handlers) ZKWalletCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ZKWalletCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	if req.KeyID == "" {
		http.Error(w, "key_id is required", http.StatusBadRequest)
		return
	}

	if req.Secret == "" {
		http.Error(w, "secret is required", http.StatusBadRequest)
		return
	}

	if req.Chain == "" {
		http.Error(w, "chain is required", http.StatusBadRequest)
		return
	}

	// Decode secret from hex
	secret, err := hex.DecodeString(req.Secret)
	if err != nil {
		http.Error(w, fmt.Sprintf("Invalid secret format: %v", err), http.StatusBadRequest)
		return
	}

	// Check if ZK is enabled
	if !zk.Enabled() {
		http.Error(w, "Zero-knowledge proofs are disabled (set ENABLE_ZK=true)", http.StatusServiceUnavailable)
		return
	}

	// Derive key from ZK secret
	enclave := h.kernel.GetEnclave()
	keyPair, err := enclave.DeriveKeyFromZKSecret(req.KeyID, secret, req.Chain, req.Metadata)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create ZK wallet: %v", err), http.StatusBadRequest)
		return
	}

	response := ZKWalletCreateResponse{
		Success: true,
		KeyPair: &KeyPairResponse{
			KeyID:     keyPair.ID,
			PublicKey: fmt.Sprintf("0x%x", keyPair.PublicKey),
			Chain:     req.Chain,
			CreatedAt: keyPair.CreatedAt,
			Metadata:  keyPair.Metadata,
		},
		Message: "ZK wallet created successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GoogleLogin handles Google login wallet creation
func (h *Handlers) GoogleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req GoogleLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	if req.KeyID == "" {
		http.Error(w, "key_id is required", http.StatusBadRequest)
		return
	}

	if req.GoogleUserID == "" {
		http.Error(w, "google_user_id is required", http.StatusBadRequest)
		return
	}

	if req.Chain == "" {
		http.Error(w, "chain is required", http.StatusBadRequest)
		return
	}

	// Derive key from Google user ID
	enclave := h.kernel.GetEnclave()
	keyPair, err := enclave.DeriveKeyFromGoogleID(req.KeyID, req.GoogleUserID, req.Chain, req.Metadata)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create Google login wallet: %v", err), http.StatusBadRequest)
		return
	}

	// Generate session token
	token := generateSessionToken(req.GoogleUserID)

	response := GoogleLoginResponse{
		Success: true,
		KeyPair: &KeyPairResponse{
			KeyID:     keyPair.ID,
			PublicKey: fmt.Sprintf("0x%x", keyPair.PublicKey),
			Chain:     req.Chain,
			CreatedAt: keyPair.CreatedAt,
			Metadata:  keyPair.Metadata,
		},
		Token:     token,
		ExpiresAt: time.Now().Add(24 * time.Hour).Format(time.RFC3339),
		Message:   "Google login wallet created successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
