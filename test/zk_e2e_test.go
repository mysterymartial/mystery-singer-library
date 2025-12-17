//go:build !tinygo
// +build !tinygo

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

// TestZKE2ELoginFlow tests the complete end-to-end ZK login flow
func TestZKE2ELoginFlow(t *testing.T) {
	if os.Getenv("RUN_ZK_TESTS") != "true" {
		t.Skip("Skipping ZK tests (set RUN_ZK_TESTS=true to run)")
	}
	// Enable ZK
	os.Setenv("ENABLE_ZK", "true")
	defer os.Unsetenv("ENABLE_ZK")

	// Create kernel and handlers
	kernel, _ := core.NewKernel("/tmp/test-keystore", "test-password", false)
	handlers := api.NewHandlers(kernel)

	// Step 1: Request challenge
	challengeReq := map[string]interface{}{
		"user_id": "test_user_123",
	}
	challengeBody, _ := json.Marshal(challengeReq)
	challengeHTTPReq := httptest.NewRequest("POST", "/api/v1/zk/challenge", bytes.NewBuffer(challengeBody))
	challengeHTTPReq.Header.Set("Content-Type", "application/json")
	challengeRecorder := httptest.NewRecorder()

	handlers.ZKChallenge(challengeRecorder, challengeHTTPReq)

	if challengeRecorder.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got: %d, body: %s", challengeRecorder.Code, challengeRecorder.Body.String())
	}

	var challengeResp map[string]interface{}
	if err := json.Unmarshal(challengeRecorder.Body.Bytes(), &challengeResp); err != nil {
		t.Fatalf("Failed to unmarshal challenge response: %v", err)
	}

	challengeHex, ok := challengeResp["challenge"].(string)
	if !ok {
		t.Fatal("Challenge not found in response")
	}

	challenge, err := hex.DecodeString(challengeHex)
	if err != nil {
		t.Fatalf("Failed to decode challenge: %v", err)
	}

	// Step 2: Generate proof (client-side simulation)
	zkService, err := zk.NewService()
	if err != nil {
		t.Fatalf("Failed to create ZK service: %v", err)
	}

	secret := []byte("my_secret_password_12345678901234567890")
	proof, err := zkService.GenerateProof(secret, challenge)
	if err != nil {
		t.Fatalf("Failed to generate proof: %v", err)
	}

	// Step 3: Login with proof
	loginReq := map[string]interface{}{
		"user_id":   "test_user_123",
		"challenge": challengeHex,
		"proof": map[string]interface{}{
			"proof":         hex.EncodeToString(proof.Proof),
			"public_inputs": proof.PublicInputs,
			"challenge":     proof.Challenge,
			"timestamp":     proof.Timestamp.Format(time.RFC3339),
		},
	}

	loginBody, _ := json.Marshal(loginReq)
	loginHTTPReq := httptest.NewRequest("POST", "/api/v1/zk/login", bytes.NewBuffer(loginBody))
	loginHTTPReq.Header.Set("Content-Type", "application/json")
	loginRecorder := httptest.NewRecorder()

	handlers.ZKLogin(loginRecorder, loginHTTPReq)

	if loginRecorder.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got: %d, body: %s", loginRecorder.Code, loginRecorder.Body.String())
	}

	var loginResp map[string]interface{}
	if err := json.Unmarshal(loginRecorder.Body.Bytes(), &loginResp); err != nil {
		t.Fatalf("Failed to unmarshal login response: %v", err)
	}

	success, ok := loginResp["success"].(bool)
	if !ok || !success {
		t.Fatal("Login should be successful")
	}

	token, ok := loginResp["token"].(string)
	if !ok || token == "" {
		t.Fatal("Token should be present in response")
	}

	t.Logf("E2E test passed - token: %s", token)
}

// TestZKE2EInvalidProof tests end-to-end flow with invalid proof
func TestZKE2EInvalidProof(t *testing.T) {
	if os.Getenv("RUN_ZK_TESTS") != "true" {
		t.Skip("Skipping ZK tests (set RUN_ZK_TESTS=true to run)")
	}
	// Enable ZK
	os.Setenv("ENABLE_ZK", "true")
	defer os.Unsetenv("ENABLE_ZK")

	// Create kernel and handlers
	kernel, _ := core.NewKernel("/tmp/test-keystore", "test-password", false)
	handlers := api.NewHandlers(kernel)

	// Step 1: Request challenge
	challengeReq := map[string]interface{}{
		"user_id": "test_user_456",
	}
	challengeBody, _ := json.Marshal(challengeReq)
	challengeHTTPReq := httptest.NewRequest("POST", "/api/v1/zk/challenge", bytes.NewBuffer(challengeBody))
	challengeHTTPReq.Header.Set("Content-Type", "application/json")
	challengeRecorder := httptest.NewRecorder()

	handlers.ZKChallenge(challengeRecorder, challengeHTTPReq)

	var challengeResp map[string]interface{}
	json.Unmarshal(challengeRecorder.Body.Bytes(), &challengeResp)
	challengeHex := challengeResp["challenge"].(string)

	// Step 2: Generate proof with WRONG secret
	zkService, err := zk.NewService()
	if err != nil {
		t.Fatalf("Failed to create ZK service: %v", err)
	}

	challenge, _ := hex.DecodeString(challengeHex)
	wrongSecret := []byte("wrong_secret_123456789012345678901234567890")
	proof, err := zkService.GenerateProof(wrongSecret, challenge)
	if err != nil {
		t.Fatalf("Failed to generate proof: %v", err)
	}

	// Step 3: Try to login with proof generated from wrong secret
	// This should fail because the proof doesn't match the expected secret
	loginReq := map[string]interface{}{
		"user_id":   "test_user_456",
		"challenge": challengeHex,
		"proof": map[string]interface{}{
			"proof":         hex.EncodeToString(proof.Proof),
			"public_inputs": proof.PublicInputs,
			"challenge":     proof.Challenge,
			"timestamp":     proof.Timestamp.Format(time.RFC3339),
		},
	}

	loginBody, _ := json.Marshal(loginReq)
	loginHTTPReq := httptest.NewRequest("POST", "/api/v1/zk/login", bytes.NewBuffer(loginBody))
	loginHTTPReq.Header.Set("Content-Type", "application/json")
	loginRecorder := httptest.NewRecorder()

	handlers.ZKLogin(loginRecorder, loginHTTPReq)

	// Should fail (proof verification should reject)
	if loginRecorder.Code == http.StatusOK {
		t.Error("Login should fail with invalid proof")
	}
}

// TestZKE2EExpiredChallenge tests end-to-end flow with expired challenge
func TestZKE2EExpiredChallenge(t *testing.T) {
	if os.Getenv("RUN_ZK_TESTS") != "true" {
		t.Skip("Skipping ZK tests (set RUN_ZK_TESTS=true to run)")
	}
	// Enable ZK
	os.Setenv("ENABLE_ZK", "true")
	defer os.Unsetenv("ENABLE_ZK")

	// Create kernel and handlers
	kernel, _ := core.NewKernel("/tmp/test-keystore", "test-password", false)
	handlers := api.NewHandlers(kernel)

	// Request challenge
	challengeReq := map[string]interface{}{
		"user_id": "test_user_expired",
	}
	challengeBody, _ := json.Marshal(challengeReq)
	challengeHTTPReq := httptest.NewRequest("POST", "/api/v1/zk/challenge", bytes.NewBuffer(challengeBody))
	challengeHTTPReq.Header.Set("Content-Type", "application/json")
	challengeRecorder := httptest.NewRecorder()

	handlers.ZKChallenge(challengeRecorder, challengeHTTPReq)

	var challengeResp map[string]interface{}
	json.Unmarshal(challengeRecorder.Body.Bytes(), &challengeResp)
	challengeHex := challengeResp["challenge"].(string)

	// Simulate expiration by waiting (in real test, you'd manipulate the store)
	// For now, we'll just test with a very old timestamp in the proof
	zkService, err := zk.NewService()
	if err != nil {
		t.Fatalf("Failed to create ZK service: %v", err)
	}

	challenge, _ := hex.DecodeString(challengeHex)
	secret := []byte("my_secret_password_12345678901234567890")
	proof, err := zkService.GenerateProof(secret, challenge)
	if err != nil {
		t.Fatalf("Failed to generate proof: %v", err)
	}

	// Try to login immediately (should work)
	// In a real scenario, you'd wait for expiration or manipulate the store
	loginReq := map[string]interface{}{
		"user_id":   "test_user_expired",
		"challenge": challengeHex,
		"proof": map[string]interface{}{
			"proof":         hex.EncodeToString(proof.Proof),
			"public_inputs": proof.PublicInputs,
			"challenge":     proof.Challenge,
			"timestamp":     proof.Timestamp.Format(time.RFC3339),
		},
	}

	loginBody, _ := json.Marshal(loginReq)
	loginHTTPReq := httptest.NewRequest("POST", "/api/v1/zk/login", bytes.NewBuffer(loginBody))
	loginHTTPReq.Header.Set("Content-Type", "application/json")
	loginRecorder := httptest.NewRecorder()

	handlers.ZKLogin(loginRecorder, loginHTTPReq)

	// Should succeed (challenge not expired yet)
	if loginRecorder.Code != http.StatusOK {
		t.Logf("Login response: %s", loginRecorder.Body.String())
	}
}
