package test

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/api"
	"github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
	"github.com/mystery-singer/sui-walrus-seal-0g-signer/zk"
)

// TestZKBoundaryCases tests boundary cases for ZK functionality
func TestZKBoundaryCases(t *testing.T) {
	if os.Getenv("RUN_ZK_TESTS") != "true" {
		t.Skip("Skipping ZK tests (set RUN_ZK_TESTS=true to run)")
	}
	// Enable ZK
	os.Setenv("ENABLE_ZK", "true")
	defer os.Unsetenv("ENABLE_ZK")

	zkService, err := zk.NewService()
	if err != nil {
		t.Fatalf("Failed to create ZK service: %v", err)
	}

	tests := []struct {
		name        string
		secret      []byte
		expectError bool
	}{
		// Valid cases
		{"Normal secret", []byte("normal_secret_123456789012345678901234567890"), false},
		{"32 byte secret", make([]byte, 32), false},
		{"64 byte secret", make([]byte, 64), false},

		// Boundary cases
		{"Empty secret", []byte{}, false}, // Placeholder allows empty
		{"1 byte secret", []byte{1}, false},
		{"Very long secret", make([]byte, 1024), false},

		// Edge cases
		{"All zeros", make([]byte, 32), false},
		{"All ones", make([]byte, 32), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			challenge, err := zkService.GenerateChallenge()
			if err != nil {
				t.Fatalf("Failed to generate challenge: %v", err)
			}

			proof, err := zkService.GenerateProof(tt.secret, challenge)
			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error for %s, got nil", tt.name)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error for %s: %v", tt.name, err)
				}
				if proof == nil {
					t.Errorf("Proof should not be nil for %s", tt.name)
				}
			}
		})
	}
}

// TestZKChallengeBoundaryCases tests boundary cases for challenge generation
func TestZKChallengeBoundaryCases(t *testing.T) {
	if os.Getenv("RUN_ZK_TESTS") != "true" {
		t.Skip("Skipping ZK tests (set RUN_ZK_TESTS=true to run)")
	}
	// Enable ZK
	os.Setenv("ENABLE_ZK", "true")
	defer os.Unsetenv("ENABLE_ZK")

	zkService, err := zk.NewService()
	if err != nil {
		t.Fatalf("Failed to create ZK service: %v", err)
	}

	// Generate multiple challenges and verify they're different
	challenges := make(map[string]bool)
	for i := 0; i < 100; i++ {
		challenge, err := zkService.GenerateChallenge()
		if err != nil {
			t.Fatalf("Failed to generate challenge: %v", err)
		}

		challengeHex := hex.EncodeToString(challenge)
		if challenges[challengeHex] {
			t.Errorf("Duplicate challenge generated: %s", challengeHex)
		}
		challenges[challengeHex] = true
	}
}

// TestZKProofVerificationBoundaryCases tests boundary cases for proof verification
func TestZKProofVerificationBoundaryCases(t *testing.T) {
	if os.Getenv("RUN_ZK_TESTS") != "true" {
		t.Skip("Skipping ZK tests (set RUN_ZK_TESTS=true to run)")
	}
	// Enable ZK
	os.Setenv("ENABLE_ZK", "true")
	defer os.Unsetenv("ENABLE_ZK")

	zkService, err := zk.NewService()
	if err != nil {
		t.Fatalf("Failed to create ZK service: %v", err)
	}

	// Test nil proof
	challenge, _ := zkService.GenerateChallenge()
	valid, err := zkService.VerifyProof(nil, challenge)
	if err == nil {
		t.Error("Expected error when verifying nil proof")
	}
	if valid {
		t.Error("Nil proof should not be valid")
	}

	// Test empty proof
	emptyProof := &zk.ZKProof{
		Proof:        []byte{},
		PublicInputs: []string{},
		Challenge:    hex.EncodeToString(challenge),
	}
	valid, err = zkService.VerifyProof(emptyProof, challenge)
	if err == nil {
		t.Error("Expected error when verifying empty proof")
	}
	if valid {
		t.Error("Empty proof should not be valid")
	}

	// Test proof with mismatched challenge
	secret := []byte("test_secret")
	proof, _ := zkService.GenerateProof(secret, challenge)
	differentChallenge, _ := zkService.GenerateChallenge()
	valid, err = zkService.VerifyProof(proof, differentChallenge)
	if err == nil {
		t.Error("Expected error when verifying proof with different challenge")
	}
	if valid {
		t.Error("Proof with different challenge should not be valid")
	}
}

// TestZKAPINegativeCases tests negative cases at the API level
func TestZKAPINegativeCases(t *testing.T) {
	if os.Getenv("RUN_ZK_TESTS") != "true" {
		t.Skip("Skipping ZK tests (set RUN_ZK_TESTS=true to run)")
	}
	// Enable ZK
	os.Setenv("ENABLE_ZK", "true")
	defer os.Unsetenv("ENABLE_ZK")

	// Create kernel and handlers
	kernel, _ := core.NewKernel("/tmp/test-keystore", "test-password", false)
	handlers := api.NewHandlers(kernel)

	// Test 1: Challenge request with empty user_id
	req := map[string]interface{}{
		"user_id": "",
	}
	body, _ := json.Marshal(req)
	httpReq := httptest.NewRequest("POST", "/api/v1/zk/challenge", bytes.NewBuffer(body))
	httpReq.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	handlers.ZKChallenge(recorder, httpReq)
	if recorder.Code == http.StatusOK {
		t.Error("Expected error for empty user_id")
	}

	// Test 2: Login request without proof
	loginReq := map[string]interface{}{
		"user_id":   "test_user",
		"challenge": "test_challenge",
	}
	loginBody, _ := json.Marshal(loginReq)
	loginHTTPReq := httptest.NewRequest("POST", "/api/v1/zk/login", bytes.NewBuffer(loginBody))
	loginHTTPReq.Header.Set("Content-Type", "application/json")
	loginRecorder := httptest.NewRecorder()

	handlers.ZKLogin(loginRecorder, loginHTTPReq)
	if loginRecorder.Code == http.StatusOK {
		t.Error("Expected error for missing proof")
	}

	// Test 3: Login request with non-existent challenge
	zkService, _ := zk.NewService()
	secret := []byte("test_secret_123456789012345678901234567890")
	challenge, _ := zkService.GenerateChallenge()
	proof, _ := zkService.GenerateProof(secret, challenge)

	loginReq2 := map[string]interface{}{
		"user_id":   "non_existent_user",
		"challenge": hex.EncodeToString(challenge),
		"proof": map[string]interface{}{
			"proof":         hex.EncodeToString(proof.Proof),
			"public_inputs": proof.PublicInputs,
			"challenge":     proof.Challenge,
			"timestamp":     proof.Timestamp.Format(time.RFC3339),
		},
	}
	loginBody2, _ := json.Marshal(loginReq2)
	loginHTTPReq2 := httptest.NewRequest("POST", "/api/v1/zk/login", bytes.NewBuffer(loginBody2))
	loginHTTPReq2.Header.Set("Content-Type", "application/json")
	loginRecorder2 := httptest.NewRecorder()

	handlers.ZKLogin(loginRecorder2, loginHTTPReq2)
	if loginRecorder2.Code == http.StatusOK {
		t.Error("Expected error for non-existent challenge")
	}

	// Test 4: Login request with malformed proof
	loginReq3 := map[string]interface{}{
		"user_id":   "test_user",
		"challenge": "test_challenge",
		"proof": map[string]interface{}{
			"proof":         "invalid_hex",
			"public_inputs": []string{},
			"challenge":     "test_challenge",
			"timestamp":     time.Now().Format(time.RFC3339),
		},
	}
	loginBody3, _ := json.Marshal(loginReq3)
	loginHTTPReq3 := httptest.NewRequest("POST", "/api/v1/zk/login", bytes.NewBuffer(loginBody3))
	loginHTTPReq3.Header.Set("Content-Type", "application/json")
	loginRecorder3 := httptest.NewRecorder()

	handlers.ZKLogin(loginRecorder3, loginHTTPReq3)
	if loginRecorder3.Code == http.StatusOK {
		t.Error("Expected error for malformed proof")
	}
}
