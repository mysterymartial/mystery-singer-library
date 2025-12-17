package test

import (
	"testing"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
)

func TestMnemonicToSeed(t *testing.T) {
	// Test valid 12-word mnemonic
	mnemonic := "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"
	passphrase := ""

	seed, err := core.MnemonicToSeed(mnemonic, passphrase)
	if err != nil {
		t.Fatalf("Failed to convert mnemonic to seed: %v", err)
	}

	if len(seed) != 64 {
		t.Fatalf("Expected seed length 64, got %d", len(seed))
	}

	// Test with passphrase
	passphrase = "test-passphrase"
	seed2, err := core.MnemonicToSeed(mnemonic, passphrase)
	if err != nil {
		t.Fatalf("Failed to convert mnemonic to seed with passphrase: %v", err)
	}

	if len(seed2) != 64 {
		t.Fatalf("Expected seed length 64, got %d", len(seed2))
	}

	// Seeds should be different with different passphrases
	if string(seed) == string(seed2) {
		t.Fatal("Seeds should be different with different passphrases")
	}
}

func TestMnemonicToSeedInvalid(t *testing.T) {
	// Test invalid mnemonic (too short)
	mnemonic := "abandon ability able"
	_, err := core.MnemonicToSeed(mnemonic, "")
	if err == nil {
		t.Fatal("Expected error for invalid mnemonic")
	}

	// Test invalid mnemonic (invalid word)
	mnemonic = "abandon ability able about above absent absorb abstract absurd abuse access invalid"
	_, err = core.MnemonicToSeed(mnemonic, "")
	if err == nil {
		t.Fatal("Expected error for invalid word")
	}
}

func TestSeedToPrivateKey(t *testing.T) {
	// Generate test seed
	seed := make([]byte, 64)
	for i := range seed {
		seed[i] = byte(i)
	}

	// Test Ed25519 chain (Sui)
	privateKey, err := core.SeedToPrivateKey(seed, "sui", 0, 0, 0)
	if err != nil {
		t.Fatalf("Failed to derive private key for Sui: %v", err)
	}

	if len(privateKey) != 64 {
		t.Fatalf("Expected private key length 64, got %d", len(privateKey))
	}

	// Test XDC (ECDSA)
	privateKey2, err := core.SeedToPrivateKey(seed, "xdc", 0, 0, 0)
	if err != nil {
		t.Fatalf("Failed to derive private key for XDC: %v", err)
	}

	if len(privateKey2) != 32 {
		t.Fatalf("Expected private key length 32, got %d", len(privateKey2))
	}

	// Keys should be different for different chains
	if string(privateKey) == string(privateKey2) {
		t.Fatal("Keys should be different for different chains")
	}
}

func TestImportSeedPhrase(t *testing.T) {
	// Create temporary keystore
	keystorePath := t.TempDir()
	enclave, err := core.NewSecureEnclave(keystorePath, "test-password", false)
	if err != nil {
		t.Fatalf("Failed to create enclave: %v", err)
	}

	// Test seed phrase import
	mnemonic := "abandon ability able about above absent absorb abstract absurd abuse access accident"
	keyPairs, err := enclave.ImportSeedPhrase("test-seed", mnemonic, "", nil)
	if err != nil {
		t.Fatalf("Failed to import seed phrase: %v", err)
	}

	// Should have keys for all chains
	expectedChains := []string{"sui", "0g", "seal", "walrus", "xdc", "solana", "ethereum"}
	for _, chain := range expectedChains {
		if keyPair, exists := keyPairs[chain]; !exists {
			t.Fatalf("Missing key pair for chain: %s", chain)
		} else if keyPair == nil {
			t.Fatalf("Key pair is nil for chain: %s", chain)
		} else if keyPair.ID == "" {
			t.Fatalf("Key pair ID is empty for chain: %s", chain)
		}
	}
}

func TestImportSeedPhraseBoundary(t *testing.T) {
	keystorePath := t.TempDir()
	enclave, err := core.NewSecureEnclave(keystorePath, "test-password", false)
	if err != nil {
		t.Fatalf("Failed to create enclave: %v", err)
	}

	// Test empty mnemonic
	_, err = enclave.ImportSeedPhrase("test", "", "", nil)
	if err == nil {
		t.Fatal("Expected error for empty mnemonic")
	}

	// Test invalid mnemonic
	_, err = enclave.ImportSeedPhrase("test", "invalid mnemonic", "", nil)
	if err == nil {
		t.Fatal("Expected error for invalid mnemonic")
	}

	// Test duplicate key ID
	mnemonic := "abandon ability able about above absent absorb abstract absurd abuse access accident"
	_, err = enclave.ImportSeedPhrase("test", mnemonic, "", nil)
	if err != nil {
		t.Fatalf("Failed to import seed phrase: %v", err)
	}

	// Try to import again with same ID
	_, err = enclave.ImportSeedPhrase("test", mnemonic, "", nil)
	if err == nil {
		t.Fatal("Expected error for duplicate key ID")
	}
}
