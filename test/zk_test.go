package test

import (
	"encoding/hex"
	"os"
	"testing"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/zk"
)

// TestZKDisabled tests behavior when ZK is disabled
func TestZKDisabled(t *testing.T) {
	// Ensure ZK is disabled
	os.Setenv("ENABLE_ZK", "false")
	defer os.Unsetenv("ENABLE_ZK")

	// Try to create ZK service
	_, err := zk.NewService()
	if err == nil {
		t.Error("Expected error when ZK is disabled")
	}

	if err != zk.ErrZKDisabled {
		t.Errorf("Expected ErrZKDisabled, got: %v", err)
	}
}

// TestZKChallengeGeneration tests challenge generation
func TestZKChallengeGeneration(t *testing.T) {
	if os.Getenv("RUN_ZK_TESTS") != "true" {
		t.Skip("Skipping ZK tests (set RUN_ZK_TESTS=true to run)")
	}
	// Enable ZK
	os.Setenv("ENABLE_ZK", "true")
	defer os.Unsetenv("ENABLE_ZK")

	// Create ZK service
	zkService, err := zk.NewService()
	if err != nil {
		t.Fatalf("Failed to create ZK service: %v", err)
	}

	// Generate challenge
	challenge, err := zkService.GenerateChallenge()
	if err != nil {
		t.Fatalf("Failed to generate challenge: %v", err)
	}

	// Verify challenge is 32 bytes
	if len(challenge) != 32 {
		t.Errorf("Expected challenge length 32, got: %d", len(challenge))
	}

	// Verify challenge is not all zeros
	allZeros := true
	for _, b := range challenge {
		if b != 0 {
			allZeros = false
			break
		}
	}
	if allZeros {
		t.Error("Challenge should not be all zeros")
	}
}

// TestZKProofGeneration tests proof generation
func TestZKProofGeneration(t *testing.T) {
	if os.Getenv("RUN_ZK_TESTS") != "true" {
		t.Skip("Skipping ZK tests (set RUN_ZK_TESTS=true to run)")
	}
	// Enable ZK
	os.Setenv("ENABLE_ZK", "true")
	defer os.Unsetenv("ENABLE_ZK")

	// Create ZK service
	zkService, err := zk.NewService()
	if err != nil {
		t.Fatalf("Failed to create ZK service: %v", err)
	}

	// Generate challenge
	challenge, err := zkService.GenerateChallenge()
	if err != nil {
		t.Fatalf("Failed to generate challenge: %v", err)
	}

	// Generate secret
	secret := []byte("test_secret_123456789012345678901234567890")

	// Generate proof
	proof, err := zkService.GenerateProof(secret, challenge)
	if err != nil {
		t.Fatalf("Failed to generate proof: %v", err)
	}

	// Verify proof structure
	if proof == nil {
		t.Error("Proof should not be nil")
	}

	if len(proof.Proof) == 0 {
		t.Error("Proof data should not be empty")
	}

	if proof.Challenge != hex.EncodeToString(challenge) {
		t.Error("Proof challenge should match input challenge")
	}

	if len(proof.PublicInputs) == 0 {
		t.Error("Proof should have public inputs")
	}
}

// TestZKProofVerification tests proof verification
func TestZKProofVerification(t *testing.T) {
	if os.Getenv("RUN_ZK_TESTS") != "true" {
		t.Skip("Skipping ZK tests (set RUN_ZK_TESTS=true to run)")
	}
	// Enable ZK
	os.Setenv("ENABLE_ZK", "true")
	defer os.Unsetenv("ENABLE_ZK")

	// Create ZK service
	zkService, err := zk.NewService()
	if err != nil {
		t.Fatalf("Failed to create ZK service: %v", err)
	}

	// Generate challenge
	challenge, err := zkService.GenerateChallenge()
	if err != nil {
		t.Fatalf("Failed to generate challenge: %v", err)
	}

	// Generate secret
	secret := []byte("test_secret_123456789012345678901234567890")

	// Generate proof
	proof, err := zkService.GenerateProof(secret, challenge)
	if err != nil {
		t.Fatalf("Failed to generate proof: %v", err)
	}

	// Verify proof
	valid, err := zkService.VerifyProof(proof, challenge)
	if err != nil {
		t.Fatalf("Failed to verify proof: %v", err)
	}

	if !valid {
		t.Error("Proof should be valid")
	}
}

// TestZKProofVerificationInvalidChallenge tests proof verification with invalid challenge
func TestZKProofVerificationInvalidChallenge(t *testing.T) {
	if os.Getenv("RUN_ZK_TESTS") != "true" {
		t.Skip("Skipping ZK tests (set RUN_ZK_TESTS=true to run)")
	}
	// Enable ZK
	os.Setenv("ENABLE_ZK", "true")
	defer os.Unsetenv("ENABLE_ZK")

	// Create ZK service
	zkService, err := zk.NewService()
	if err != nil {
		t.Fatalf("Failed to create ZK service: %v", err)
	}

	// Generate challenge
	challenge, err := zkService.GenerateChallenge()
	if err != nil {
		t.Fatalf("Failed to generate challenge: %v", err)
	}

	// Generate different challenge
	differentChallenge, err := zkService.GenerateChallenge()
	if err != nil {
		t.Fatalf("Failed to generate different challenge: %v", err)
	}

	// Generate secret
	secret := []byte("test_secret_123456789012345678901234567890")

	// Generate proof with first challenge
	proof, err := zkService.GenerateProof(secret, challenge)
	if err != nil {
		t.Fatalf("Failed to generate proof: %v", err)
	}

	// Try to verify with different challenge
	valid, err := zkService.VerifyProof(proof, differentChallenge)
	if err == nil {
		t.Error("Expected error when verifying with different challenge")
	}

	if valid {
		t.Error("Proof should not be valid with different challenge")
	}
}
