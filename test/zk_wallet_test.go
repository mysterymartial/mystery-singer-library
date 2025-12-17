package test

import (
	"encoding/hex"
	"os"
	"testing"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
)

func TestDeriveKeyFromZKSecret(t *testing.T) {
	// Enable ZK for testing
	os.Setenv("ENABLE_ZK", "true")
	defer os.Unsetenv("ENABLE_ZK")

	// Create temporary keystore
	keystorePath := t.TempDir()
	enclave, err := core.NewSecureEnclave(keystorePath, "test-password", false)
	if err != nil {
		t.Fatalf("Failed to create enclave: %v", err)
	}

	// Test ZK secret derivation
	secret := []byte("test-zk-secret-123456789012345678901234567890")
	keyPair, err := enclave.DeriveKeyFromZKSecret("zk-wallet", secret, "sui", nil)
	if err != nil {
		t.Fatalf("Failed to derive key from ZK secret: %v", err)
	}

	if keyPair == nil {
		t.Fatal("Key pair is nil")
	}

	if keyPair.ID != "zk-wallet" {
		t.Fatalf("Expected key ID 'zk-wallet', got '%s'", keyPair.ID)
	}

	if len(keyPair.PublicKey) != 32 {
		t.Fatalf("Expected public key length 32, got %d", len(keyPair.PublicKey))
	}

	// Check metadata
	if keyPair.Metadata["source"] != "zk_secret" {
		t.Fatalf("Expected source 'zk_secret', got '%s'", keyPair.Metadata["source"])
	}

	if keyPair.Metadata["chain"] != "sui" {
		t.Fatalf("Expected chain 'sui', got '%s'", keyPair.Metadata["chain"])
	}
}

func TestDeriveKeyFromZKSecretMultipleChains(t *testing.T) {
	os.Setenv("ENABLE_ZK", "true")
	defer os.Unsetenv("ENABLE_ZK")

	keystorePath := t.TempDir()
	enclave, err := core.NewSecureEnclave(keystorePath, "test-password", false)
	if err != nil {
		t.Fatalf("Failed to create enclave: %v", err)
	}

	secret := []byte("test-zk-secret-123456789012345678901234567890")
	chains := []string{"sui", "0g", "seal", "walrus", "xdc"}

	for _, chain := range chains {
		keyID := "zk-wallet-" + chain
		keyPair, err := enclave.DeriveKeyFromZKSecret(keyID, secret, chain, nil)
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

func TestDeriveKeyFromZKSecretBoundary(t *testing.T) {
	os.Setenv("ENABLE_ZK", "true")
	defer os.Unsetenv("ENABLE_ZK")

	keystorePath := t.TempDir()
	enclave, err := core.NewSecureEnclave(keystorePath, "test-password", false)
	if err != nil {
		t.Fatalf("Failed to create enclave: %v", err)
	}

	// Test empty secret
	_, err = enclave.DeriveKeyFromZKSecret("test", []byte{}, "sui", nil)
	if err == nil {
		t.Fatal("Expected error for empty secret")
	}

	// Test invalid chain
	secret := []byte("test-secret")
	_, err = enclave.DeriveKeyFromZKSecret("test", secret, "invalid-chain", nil)
	if err == nil {
		t.Fatal("Expected error for invalid chain")
	}

	// Test duplicate key ID
	_, err = enclave.DeriveKeyFromZKSecret("test", secret, "sui", nil)
	if err != nil {
		t.Fatalf("Failed to derive key: %v", err)
	}

	// Try to derive again with same ID
	_, err = enclave.DeriveKeyFromZKSecret("test", secret, "sui", nil)
	if err == nil {
		t.Fatal("Expected error for duplicate key ID")
	}
}

func TestDeriveKeyFromZKSecretDeterministic(t *testing.T) {
	os.Setenv("ENABLE_ZK", "true")
	defer os.Unsetenv("ENABLE_ZK")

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

	// Same secret should produce same key
	secret := []byte("test-zk-secret-123456789012345678901234567890")

	keyPair1, err := enclave1.DeriveKeyFromZKSecret("test", secret, "sui", nil)
	if err != nil {
		t.Fatalf("Failed to derive key: %v", err)
	}

	keyPair2, err := enclave2.DeriveKeyFromZKSecret("test", secret, "sui", nil)
	if err != nil {
		t.Fatalf("Failed to derive key: %v", err)
	}

	// Public keys should be the same (deterministic)
	if hex.EncodeToString(keyPair1.PublicKey) != hex.EncodeToString(keyPair2.PublicKey) {
		t.Fatal("Keys should be deterministic (same secret = same key)")
	}
}
