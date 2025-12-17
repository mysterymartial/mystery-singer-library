package test

import (
	_ "encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
)

// TestExternalSigningDisabled tests behavior when external signing is disabled
func TestExternalSigningDisabled(t *testing.T) {
	// Ensure external signing is disabled
	err := os.Setenv("ENABLE_HARDWARE_WALLET", "false")
	if err != nil {
		return
	}
	defer func() {
		err := os.Unsetenv("ENABLE_HARDWARE_WALLET")
		if err != nil {

		}
	}()

	// Try to get external signer
	_, err = core.GetExternalSigner("ledger")
	if err == nil {
		t.Error("Expected error when external signing is disabled")
	}

	if !errors.Is(err, core.ErrExternalSigningDisabled) {
		t.Errorf("Expected ErrExternalSigningDisabled, got: %v", err)
	}
}

// TestExternalSignerRegistration tests external signer registration
func TestExternalSignerRegistration(t *testing.T) {
	// Enable external signing
	err := os.Setenv("ENABLE_HARDWARE_WALLET", "true")
	if err != nil {
		return
	}
	defer func() {
		err := os.Unsetenv("ENABLE_HARDWARE_WALLET")
		if err != nil {

		}
	}()

	// Create mock signer
	mockSigner := &MockExternalSigner{
		name:      "mock",
		connected: true,
	}

	// Register signer
	err = core.RegisterExternalSigner(mockSigner)
	if err != nil {
		t.Fatalf("Failed to register signer: %v", err)
	}

	// Get signer
	signer, err := core.GetExternalSigner("mock")
	if err != nil {
		t.Fatalf("Failed to get signer: %v", err)
	}

	if signer.Name() != "mock" {
		t.Errorf("Expected signer name 'mock', got: %s", signer.Name())
	}
}

// TestLedgerSignerInitialization tests Ledger signer initialization
// Note: This test will fail if no Ledger device is connected (expected in CI)
func TestLedgerSignerInitialization(t *testing.T) {
	// Enable external signing
	err := os.Setenv("ENABLE_HARDWARE_WALLET", "true")
	if err != nil {
		return
	}
	defer func() {
		err := os.Unsetenv("ENABLE_HARDWARE_WALLET")
		if err != nil {

		}
	}()

	// Try to get Ledger signer
	signer, err := core.GetExternalSigner("ledger")

	// If no device is connected, that's expected in test environment
	if err != nil {
		if errors.Is(err, core.ErrExternalSignerNotFound) {
			t.Skip("Ledger signer not registered (no device connected)")
		}
		// Other errors are acceptable (device not found, etc.)
		return
	}

	if signer == nil {
		t.Error("Expected signer, got nil")
		return
	}

	if signer.Name() != "ledger" {
		t.Errorf("Expected signer name 'ledger', got: %s", signer.Name())
	}
}

// TestChainSpecificSigning tests chain-specific signing functionality
func TestChainSpecificSigning(t *testing.T) {
	// Enable external signing
	err := os.Setenv("ENABLE_HARDWARE_WALLET", "true")
	if err != nil {
		return
	}
	defer func() {
		err := os.Unsetenv("ENABLE_HARDWARE_WALLET")
		if err != nil {

		}
	}()

	// Test UseExternalSignerWithChain for all chains
	chains := []string{"sui", "walrus", "seal", "0g", "xdc"}

	for _, chain := range chains {
		path := core.GetDefaultDerivationPath(chain)
		message := []byte("test message")

		// This will fail if no device is connected (expected in tests)
		_, err := core.UseExternalSignerWithChain("ledger", chain, path, message)

		// Acceptable errors: device not found, not connected, etc.
		if err != nil {
			if errors.Is(err, core.ErrExternalSigningDisabled) {
				t.Fatalf("External signing should be enabled")
			}
			// Other errors are expected when no device is connected
		}
	}
}

// TestDerivationPaths tests BIP44 derivation path generation
func TestDerivationPaths(t *testing.T) {
	tests := []struct {
		chain    string
		account  uint32
		change   uint32
		address  uint32
		expected string
	}{
		{"sui", 0, 0, 0, "m/44'/784'/0'/0/0"},
		{"0g", 0, 0, 0, "m/44'/784'/0'/0/0"},
		{"seal", 0, 0, 0, "m/44'/784'/0'/0/0"},
		{"walrus", 0, 0, 0, "m/44'/784'/0'/0/0"},
		{"xdc", 0, 0, 0, "m/44'/550'/0'/0/0"},
		{"sui", 1, 0, 0, "m/44'/784'/1'/0/0"},
		{"sui", 0, 1, 0, "m/44'/784'/0'/1/0"},
		{"sui", 0, 0, 1, "m/44'/784'/0'/0/1"},
	}

	for _, tt := range tests {
		path := core.GetDerivationPath(tt.chain, tt.account, tt.change, tt.address)
		if path != tt.expected {
			t.Errorf("GetDerivationPath(%s, %d, %d, %d) = %s, expected %s",
				tt.chain, tt.account, tt.change, tt.address, path, tt.expected)
		}
	}
}

// TestDefaultDerivationPaths tests default derivation path generation
func TestDefaultDerivationPaths(t *testing.T) {
	tests := []struct {
		chain    string
		expected string
	}{
		{"sui", "m/44'/784'/0'/0/0"},
		{"0g", "m/44'/784'/0'/0/0"},
		{"seal", "m/44'/784'/0'/0/0"},
		{"walrus", "m/44'/784'/0'/0/0"},
		{"xdc", "m/44'/550'/0'/0/0"},
	}

	for _, tt := range tests {
		path := core.GetDefaultDerivationPath(tt.chain)
		if path != tt.expected {
			t.Errorf("GetDefaultDerivationPath(%s) = %s, expected %s",
				tt.chain, path, tt.expected)
		}
	}
}

// MockExternalSigner is a mock implementation of ExternalSigner for testing
type MockExternalSigner struct {
	name      string
	connected bool
}

func (m *MockExternalSigner) Name() string {
	return m.name
}

func (m *MockExternalSigner) GetPublicKey(_ string) ([]byte, error) {
	if !m.connected {
		return nil, core.ErrDeviceNotConnected
	}
	// Return mock public key (32 bytes for Ed25519)
	return make([]byte, 32), nil
}

func (m *MockExternalSigner) Sign(_ string, _ []byte) ([]byte, error) {
	if !m.connected {
		return nil, core.ErrDeviceNotConnected
	}
	// Return mock signature (64 bytes for Ed25519)
	return make([]byte, 64), nil
}

func (m *MockExternalSigner) Close() error {
	m.connected = false
	return nil
}

func (m *MockExternalSigner) IsConnected() bool {
	return m.connected
}
