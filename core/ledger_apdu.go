//go:build !tinygo
// +build !tinygo

package core

import (
	_ "encoding/binary"
	"fmt"
	"strconv"
	_ "strings"
)

// Chain-specific APDU command builders
// Each chain has specific requirements for transaction signing

// BuildSignAPDUForChain builds a chain-specific APDU command for signing
func BuildSignAPDUForChain(chain string, derivationPath []byte, message []byte) ([]byte, error) {
	switch chain {
	case "sui", "0g", "seal", "walrus":
		// Ed25519 chains: Use standard Ed25519 signing
		return buildEd25519SignAPDU(derivationPath, message), nil
	case "xdc":
		// XDC: ECDSA signing (different format)
		return buildECDSASignAPDU(derivationPath, message), nil
	default:
		// Default to Ed25519
		return buildEd25519SignAPDU(derivationPath, message), nil
	}
}

// buildEd25519SignAPDU builds APDU for Ed25519 signing (Sui, 0G, Seal, Walrus)
func buildEd25519SignAPDU(derivationPath []byte, message []byte) []byte {
	// APDU for Ed25519 signing:
	// CLA: 0x80
	// INS: 0x04 (SIGN)
	// P1: 0x01 (show on device)
	// P2: 0x00
	// Data: derivation path (variable) + message (variable)

	data := append(derivationPath, message...)
	return buildAPDU(0x80, insSign, 0x01, 0x00, data)
}

// buildECDSASignAPDU builds APDU for ECDSA signing (XDC)
func buildECDSASignAPDU(derivationPath []byte, message []byte) []byte {
	// APDU for ECDSA signing:
	// CLA: 0xe0 (Ethereum app)
	// INS: 0x04 (SIGN)
	// P1: 0x00 (first packet)
	// P2: 0x00
	// Data: derivation path + message

	data := append(derivationPath, message...)
	return buildAPDU(0xe0, insSign, 0x00, 0x00, data)
}

// BuildGetPublicKeyAPDUForChain builds a chain-specific APDU for getting public key
func BuildGetPublicKeyAPDUForChain(chain string, derivationPath []byte) []byte {
	switch chain {
	case "sui", "0g", "seal", "walrus":
		// Ed25519: Use standard GET_PUBLIC_KEY
		return buildAPDU(0x80, insGetPublicKey, 0x00, 0x00, derivationPath)
	case "xdc":
		// XDC: ECDSA public key
		return buildAPDU(0xe0, insGetPublicKey, 0x00, 0x00, derivationPath)
	default:
		// Default to Ed25519
		return buildAPDU(0x80, insGetPublicKey, 0x00, 0x00, derivationPath)
	}
}

// SerializeTransactionForChain serializes transaction data for chain-specific signing
func SerializeTransactionForChain(chain string, txData map[string]interface{}) ([]byte, error) {
	switch chain {
	case "sui":
		return serializeSuiTransaction(txData)
	case "0g":
		return serialize0GTransaction(txData)
	case "seal":
		return serializeSealTransaction(txData)
	case "walrus":
		return serializeWalrusTransaction(txData)
	case "xdc":
		return serializeXDCTransaction(txData)
	default:
		return nil, fmt.Errorf("unsupported chain: %s", chain)
	}
}

// serializeSuiTransaction serializes Sui transaction for signing
func serializeSuiTransaction(txData map[string]interface{}) ([]byte, error) {
	// Sui uses Move serialization format
	// For hardware wallet, we use a simplified deterministic format
	// In production, use proper Move BCS serialization

	// Extract key fields
	kind := getString(txData, "kind", "")
	sender := getString(txData, "sender", "")
	recipient := getString(txData, "recipient", "")
	amount := getString(txData, "amount", "")

	// Create deterministic serialization
	data := fmt.Sprintf("%s:%s:%s:%s", kind, sender, recipient, amount)
	return []byte(data), nil
}

// serialize0GTransaction serializes 0G transaction for signing
func serialize0GTransaction(txData map[string]interface{}) ([]byte, error) {
	// 0G uses deterministic JSON serialization (already implemented in plugin)
	// Extract only transaction fields and create deterministic string
	to := getString(txData, "to", "")
	value := getString(txData, "value", "")
	data := getString(txData, "data", "")
	nonce := getUint64(txData, "nonce", 0)
	gasLimit := getUint64(txData, "gas_limit", 0)
	gasPrice := getString(txData, "gas_price", "")

	// Create deterministic serialization
	result := fmt.Sprintf("%s:%s:%s:%d:%d:%s", to, value, data, nonce, gasLimit, gasPrice)
	return []byte(result), nil
}

// serializeSealTransaction serializes Seal transaction for signing
func serializeSealTransaction(txData map[string]interface{}) ([]byte, error) {
	// Seal uses similar format to Sui (Ed25519)
	return serializeSuiTransaction(txData)
}

// serializeWalrusTransaction serializes Walrus transaction for signing
func serializeWalrusTransaction(txData map[string]interface{}) ([]byte, error) {
	// Walrus uses similar format to Sui (Ed25519)
	return serializeSuiTransaction(txData)
}

// serializeXDCTransaction serializes XDC transaction for signing
func serializeXDCTransaction(txData map[string]interface{}) ([]byte, error) {
	// XDC uses RLP encoding (EIP-155 format)
	// For hardware wallet, we use a simplified format
	// In production, use proper RLP encoding

	to := getString(txData, "to", "")
	value := getString(txData, "value", "")
	nonce := getUint64(txData, "nonce", 0)
	gasLimit := getUint64(txData, "gas_limit", 21000)
	gasPrice := getString(txData, "gas_price", "0x0")
	chainID := getUint64(txData, "chain_id", 50)

	// Create deterministic serialization
	data := fmt.Sprintf("%s:%s:%d:%d:%s:%d", to, value, nonce, gasLimit, gasPrice, chainID)
	return []byte(data), nil
}

// Helper functions
func getString(m map[string]interface{}, key string, defaultValue string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return defaultValue
}

func getUint64(m map[string]interface{}, key string, defaultValue uint64) uint64 {
	if v, ok := m[key]; ok {
		switch val := v.(type) {
		case uint64:
			return val
		case int:
			return uint64(val)
		case float64:
			return uint64(val)
		case string:
			// Try to parse
			if parsed, err := strconv.ParseUint(val, 10, 64); err == nil {
				return parsed
			}
		}
	}
	return defaultValue
}
