package core

import (
	"errors"
	"fmt"
	"os"
	"sync"
)

// ExternalSigner interface for hardware wallet integration
// Follows industry standard BIP44 derivation paths and APDU protocol
type ExternalSigner interface {
	// Name returns the signer name (e.g., "ledger", "trezor")
	Name() string
	
	// GetPublicKey retrieves the public key for a derivation path
	// Path format: "m/44'/coin'/account'/change/address" (BIP44)
	// Returns public key bytes (32 bytes for Ed25519)
	GetPublicKey(path string) ([]byte, error)
	
	// Sign signs a message using the key at the specified derivation path
	// Returns signature bytes (64 bytes for Ed25519)
	Sign(path string, message []byte) ([]byte, error)
	
	// Close closes the connection to the hardware wallet
	Close() error
	
	// IsConnected checks if the hardware wallet is connected
	IsConnected() bool
}

var (
	// ErrExternalSigningDisabled is returned when external signing is disabled
	ErrExternalSigningDisabled = errors.New("external signing is disabled (set ENABLE_HARDWARE_WALLET=true)")
	
	// ErrExternalSignerNotFound is returned when no external signer is registered
	ErrExternalSignerNotFound = errors.New("external signer not found")
	
	// ErrDeviceNotConnected is returned when hardware wallet is not connected
	ErrDeviceNotConnected = errors.New("hardware wallet not connected")
)

var (
	externalSignerRegistry = make(map[string]ExternalSigner)
	externalSignerMu       sync.RWMutex
)

// RegisterExternalSigner registers an external signer
func RegisterExternalSigner(signer ExternalSigner) error {
	externalSignerMu.Lock()
	defer externalSignerMu.Unlock()
	
	if signer == nil {
		return fmt.Errorf("signer cannot be nil")
	}
	
	name := signer.Name()
	if name == "" {
		return fmt.Errorf("signer name cannot be empty")
	}
	
	externalSignerRegistry[name] = signer
	return nil
}

// GetExternalSigner retrieves an external signer by name
func GetExternalSigner(name string) (ExternalSigner, error) {
	if !ExternalSigningEnabled() {
		return nil, ErrExternalSigningDisabled
	}
	
	externalSignerMu.RLock()
	defer externalSignerMu.RUnlock()
	
	signer, exists := externalSignerRegistry[name]
	if !exists {
		return nil, ErrExternalSignerNotFound
	}
	
	return signer, nil
}

// ExternalSigningEnabled checks if external signing is enabled
func ExternalSigningEnabled() bool {
	return os.Getenv("ENABLE_HARDWARE_WALLET") == "true"
}

// UseExternalSigner signs data using an external signer
// This is the main entry point for hardware wallet signing
func UseExternalSigner(signerName, derivationPath string, message []byte) ([]byte, error) {
	return UseExternalSignerWithChain(signerName, "", derivationPath, message)
}

// UseExternalSignerWithChain signs data using an external signer for a specific chain
// Chain parameter enables chain-specific APDU commands (e.g., Ed25519 vs ECDSA)
func UseExternalSignerWithChain(signerName, chain, derivationPath string, message []byte) ([]byte, error) {
	if !ExternalSigningEnabled() {
		return nil, ErrExternalSigningDisabled
	}
	
	signer, err := GetExternalSigner(signerName)
	if err != nil {
		return nil, err
	}
	
	if !signer.IsConnected() {
		return nil, ErrDeviceNotConnected
	}
	
	// Try to use chain-specific signing if available (LedgerSigner)
	if ledgerSigner, ok := signer.(*LedgerSigner); ok && chain != "" {
		return ledgerSigner.SignWithChain(chain, derivationPath, message)
	}
	
	// Fall back to standard Sign
	return signer.Sign(derivationPath, message)
}

// GetDerivationPath returns the BIP44 derivation path for a chain
// Industry standard paths:
// - Sui: m/44'/784'/0'/0/0 (Ed25519)
// - 0G: m/44'/784'/0'/0/0 (Ed25519, same as Sui)
// - Seal: m/44'/784'/0'/0/0 (Ed25519, same as Sui)
// - Walrus: m/44'/784'/0'/0/0 (Ed25519, same as Sui)
// - XDC: m/44'/550'/0'/0/0 (ECDSA, different coin type)
func GetDerivationPath(chain string, account, change, address uint32) string {
	// BIP44 format: m/purpose'/coin_type'/account'/change/address
	// Purpose is always 44' (BIP44)
	// Coin type varies by chain
	
	var coinType uint32
	switch chain {
	case "sui", "0g", "seal", "walrus":
		// All use Sui coin type (784) for Ed25519
		coinType = 784
	case "solana":
		coinType = 501
	case "ethereum":
		coinType = 60
	case "xdc":
		// XDC uses coin type 550 for ECDSA
		coinType = 550
	default:
		// Default to Sui coin type
		coinType = 784
	}
	
	return fmt.Sprintf("m/44'/%d'/%d'/%d/%d", coinType, account, change, address)
}

// GetDefaultDerivationPath returns the default derivation path for a chain
func GetDefaultDerivationPath(chain string) string {
	return GetDerivationPath(chain, 0, 0, 0)
}

