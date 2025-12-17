package test

import (
	"os"
	"testing"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
)

// TestHardwareWalletBoundaryCases tests boundary cases for hardware wallet functionality
func TestHardwareWalletBoundaryCases(t *testing.T) {
	// Enable external signing
	os.Setenv("ENABLE_HARDWARE_WALLET", "true")
	defer os.Unsetenv("ENABLE_HARDWARE_WALLET")

	tests := []struct {
		name         string
		chain        string
		account      uint32
		change       uint32
		address      uint32
		expectError  bool
		expectedPath string
	}{
		// Valid cases
		{"Sui default path", "sui", 0, 0, 0, false, "m/44'/784'/0'/0/0"},
		{"0G default path", "0g", 0, 0, 0, false, "m/44'/784'/0'/0/0"},
		{"XDC default path", "xdc", 0, 0, 0, false, "m/44'/550'/0'/0/0"},
		{"Sui account 1", "sui", 1, 0, 0, false, "m/44'/784'/1'/0/0"},
		{"Sui change 1", "sui", 0, 1, 0, false, "m/44'/784'/0'/1/0"},
		{"Sui address 1", "sui", 0, 0, 1, false, "m/44'/784'/0'/0/1"},

		// Boundary values
		{"Max account", "sui", ^uint32(0), 0, 0, false, "m/44'/784'/4294967295'/0/0"},
		{"Max change", "sui", 0, ^uint32(0), 0, false, "m/44'/784'/0'/4294967295/0"},
		{"Max address", "sui", 0, 0, ^uint32(0), false, "m/44'/784'/0'/0/4294967295"},

		// All chains
		{"Walrus path", "walrus", 0, 0, 0, false, "m/44'/784'/0'/0/0"},
		{"Seal path", "seal", 0, 0, 0, false, "m/44'/784'/0'/0/0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := core.GetDerivationPath(tt.chain, tt.account, tt.change, tt.address)
			if path != tt.expectedPath {
				t.Errorf("GetDerivationPath(%s, %d, %d, %d) = %s, expected %s",
					tt.chain, tt.account, tt.change, tt.address, path, tt.expectedPath)
			}
		})
	}
}

// TestHardwareWalletInvalidInputs tests invalid inputs
func TestHardwareWalletInvalidInputs(t *testing.T) {
	// Enable external signing
	os.Setenv("ENABLE_HARDWARE_WALLET", "true")
	defer os.Unsetenv("ENABLE_HARDWARE_WALLET")

	// Test invalid chain (should default to Sui coin type)
	path := core.GetDerivationPath("invalid_chain", 0, 0, 0)
	expected := "m/44'/784'/0'/0/0" // Defaults to Sui coin type
	if path != expected {
		t.Errorf("GetDerivationPath('invalid_chain', 0, 0, 0) = %s, expected %s", path, expected)
	}
}

// TestHardwareWalletEdgeCases tests edge cases
func TestHardwareWalletEdgeCases(t *testing.T) {
	// Enable external signing
	os.Setenv("ENABLE_HARDWARE_WALLET", "true")
	defer os.Unsetenv("ENABLE_HARDWARE_WALLET")

	// Test empty chain (should default to Sui)
	path := core.GetDefaultDerivationPath("")
	expected := "m/44'/784'/0'/0/0"
	if path != expected {
		t.Errorf("GetDefaultDerivationPath('') = %s, expected %s", path, expected)
	}

	// Test all supported chains
	chains := []string{"sui", "walrus", "seal", "0g", "xdc"}
	for _, chain := range chains {
		path := core.GetDefaultDerivationPath(chain)
		if path == "" {
			t.Errorf("GetDefaultDerivationPath(%s) returned empty path", chain)
		}
	}
}
