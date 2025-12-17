package xdc

import (
	"encoding/json"
	"fmt"
	"math/big"
	"time"
)

// TransactionData represents XDC transaction data
// XDC Network is EVM-compatible, so it follows Ethereum transaction format
type TransactionData struct {
	From     string `json:"from"`     // Sender address (0x...)
	To       string `json:"to"`       // Recipient address (0x...)
	Value    string `json:"value"`    // Amount in XDC (hex string)
	Data     string `json:"data"`     // Contract call data (hex string, 0x for simple transfer)
	Nonce    uint64 `json:"nonce"`    // Transaction nonce
	GasLimit uint64 `json:"gas_limit"` // Gas limit (21000 for simple transfer)
	GasPrice string `json:"gas_price"` // Gas price in Wei (hex string)
	ChainID  uint64 `json:"chain_id"`  // Chain ID (50 for mainnet, 51 for apothem testnet)
}

// BuildTransaction builds an XDC transaction from data
func BuildTransaction(data TransactionData) ([]byte, error) {
	tx := map[string]interface{}{
		"from":      data.From,
		"to":        data.To,
		"value":     data.Value,
		"data":      data.Data,
		"nonce":     data.Nonce,
		"gas_limit": data.GasLimit,
		"gas_price": data.GasPrice,
		"chain_id":  data.ChainID,
		"timestamp": time.Now().Unix(),
	}

	return json.Marshal(tx)
}

// SerializeTransaction serializes a transaction for signing
// XDC Network uses RLP encoding for transaction serialization (EVM-compatible)
// This function prepares the transaction data for signing
func SerializeTransaction(tx map[string]interface{}) ([]byte, error) {
	// Use JSON marshaling for internal representation
	// The actual RLP encoding will be handled by the client implementation
	return json.Marshal(tx)
}

// ValidateTransaction validates XDC transaction data
func ValidateTransaction(tx TransactionData) error {
	if tx.From == "" {
		return fmt.Errorf("from address is required")
	}
	if tx.To == "" {
		return fmt.Errorf("to address is required")
	}
	if tx.Value == "" {
		return fmt.Errorf("value is required")
	}
	if tx.GasLimit == 0 {
		return fmt.Errorf("gas limit must be greater than 0")
	}
	if tx.GasPrice == "" {
		return fmt.Errorf("gas price is required")
	}
	if tx.ChainID == 0 {
		return fmt.Errorf("chain ID is required")
	}

	// Validate address format (should start with 0x and be 42 characters)
	if len(tx.From) != 42 || tx.From[:2] != "0x" {
		return fmt.Errorf("invalid from address format")
	}
	if len(tx.To) != 42 || tx.To[:2] != "0x" {
		return fmt.Errorf("invalid to address format")
	}

	// Validate value is a valid hex number
	value := new(big.Int)
	if _, ok := value.SetString(tx.Value, 0); !ok {
		return fmt.Errorf("invalid value format")
	}

	// Validate gas price is a valid hex number
	gasPrice := new(big.Int)
	if _, ok := gasPrice.SetString(tx.GasPrice, 0); !ok {
		return fmt.Errorf("invalid gas price format")
	}

	return nil
}

// GetChainID returns the chain ID for XDC Network
// Mainnet: 50
// Apothem Testnet: 51
func GetChainID(network string) uint64 {
	switch network {
	case "mainnet":
		return 50
	case "apothem", "testnet":
		return 51
	default:
		return 50 // Default to mainnet
	}
}







