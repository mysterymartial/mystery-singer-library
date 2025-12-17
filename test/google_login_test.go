package test

import (
	"encoding/hex"
	"testing"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
)

func TestDeriveKeyFromGoogleID(t *testing.T) {
	// Create temporary keystore
	keystorePath := t.TempDir()
	enclave, err := core.NewSecureEnclave(keystorePath, "test-password", false)
	if err != nil {
		t.Fatalf("Failed to create enclave: %v", err)
	}

	// Test Google ID derivation
	googleUserID := "google-user-123456789"
	keyPair, err := enclave.DeriveKeyFromGoogleID("google-wallet", googleUserID, "sui", nil)
	if err != nil {
		t.Fatalf("Failed to derive key from Google ID: %v", err)
	}

	if keyPair == nil {
		t.Fatal("Key pair is nil")
	}

	if keyPair.ID != "google-wallet" {
		t.Fatalf("Expected key ID 'google-wallet', got '%s'", keyPair.ID)
	}

	if len(keyPair.PublicKey) != 32 {
		t.Fatalf("Expected public key length 32, got %d", len(keyPair.PublicKey))
	}

	// Check metadata
	if keyPair.Metadata["source"] != "google_login" {
		t.Fatalf("Expected source 'google_login', got '%s'", keyPair.Metadata["source"])
	}

	if keyPair.Metadata["chain"] != "sui" {
		t.Fatalf("Expected chain 'sui', got '%s'", keyPair.Metadata["chain"])
	}

	if keyPair.Metadata["google_user_id"] != googleUserID {
		t.Fatalf("Expected Google user ID '%s', got '%s'", googleUserID, keyPair.Metadata["google_user_id"])
	}
}

func TestDeriveKeyFromGoogleIDMultipleChains(t *testing.T) {
	keystorePath := t.TempDir()
	enclave, err := core.NewSecureEnclave(keystorePath, "test-password", false)
	if err != nil {
		t.Fatalf("Failed to create enclave: %v", err)
	}

	googleUserID := "google-user-123456789"
	chains := []string{"sui", "0g", "seal", "walrus", "xdc"}

	for _, chain := range chains {
		keyID := "google-wallet-" + chain
		keyPair, err := enclave.DeriveKeyFromGoogleID(keyID, googleUserID, chain, nil)
		if err != nil {
			t.Fatalf("Failed to derive key for chain %s: %v", chain, err)
		}

		if keyPair == nil {
			t.Fatalf("Key pair is nil for chain: %s", chain)
		}

		if keyPair.Metadata["chain"] != chain {
			t.Fatalf("Expected chain '%s', got '%s'", chain, keyPair.Metadata["chain"])
		}
	}
}

func TestDeriveKeyFromGoogleIDBoundary(t *testing.T) {
	keystorePath := t.TempDir()
	enclave, err := core.NewSecureEnclave(keystorePath, "test-password", false)
	if err != nil {
		t.Fatalf("Failed to create enclave: %v", err)
	}

	// Test empty Google user ID
	_, err = enclave.DeriveKeyFromGoogleID("test", "", "sui", nil)
	if err == nil {
		t.Fatal("Expected error for empty Google user ID")
	}

	// Test invalid chain
	_, err = enclave.DeriveKeyFromGoogleID("test", "google-user-123", "invalid-chain", nil)
	if err == nil {
		t.Fatal("Expected error for invalid chain")
	}

	// Test duplicate key ID
	_, err = enclave.DeriveKeyFromGoogleID("test", "google-user-123", "sui", nil)
	if err != nil {
		t.Fatalf("Failed to derive key: %v", err)
	}

	// Try to derive again with same ID
	_, err = enclave.DeriveKeyFromGoogleID("test", "google-user-123", "sui", nil)
	if err == nil {
		t.Fatal("Expected error for duplicate key ID")
	}
}

func TestDeriveKeyFromGoogleIDDeterministic(t *testing.T) {
	keystorePath1 := t.TempDir()
	enclave1, err := core.NewSecureEnclave(keystorePath1, "test-password", false)
	if err != nil {
		t.Fatalf("Failed to create enclave: %v", err)
	}

	keystorePath2 := t.TempDir()
	enclave2, err := core.NewSecureEnclave(keystorePath2, "test-password", false)
	if err != nil {
		t.Fatalf("Failed to create enclave: %v", err)
	}

	// Same Google user ID should produce same key
	googleUserID := "google-user-123456789"

	keyPair1, err := enclave1.DeriveKeyFromGoogleID("test", googleUserID, "sui", nil)
	if err != nil {
		t.Fatalf("Failed to derive key: %v", err)
	}

	keyPair2, err := enclave2.DeriveKeyFromGoogleID("test", googleUserID, "sui", nil)
	if err != nil {
		t.Fatalf("Failed to derive key: %v", err)
	}

	// Public keys should be the same (deterministic)
	if hex.EncodeToString(keyPair1.PublicKey) != hex.EncodeToString(keyPair2.PublicKey) {
		t.Fatal("Keys should be deterministic (same Google user ID = same key)")
	}
}

func TestDeriveKeyFromGoogleIDDifferentUsers(t *testing.T) {
	keystorePath := t.TempDir()
	enclave, err := core.NewSecureEnclave(keystorePath, "test-password", false)
	if err != nil {
		t.Fatalf("Failed to create enclave: %v", err)
	}

	// Different Google user IDs should produce different keys
	userID1 := "google-user-111"
	userID2 := "google-user-222"

	keyPair1, err := enclave.DeriveKeyFromGoogleID("test1", userID1, "sui", nil)
	if err != nil {
		t.Fatalf("Failed to derive key: %v", err)
	}

	keyPair2, err := enclave.DeriveKeyFromGoogleID("test2", userID2, "sui", nil)
	if err != nil {
		t.Fatalf("Failed to derive key: %v", err)
	}

	// Public keys should be different
	if hex.EncodeToString(keyPair1.PublicKey) == hex.EncodeToString(keyPair2.PublicKey) {
		t.Fatal("Keys should be different for different Google user IDs")
	}
}
