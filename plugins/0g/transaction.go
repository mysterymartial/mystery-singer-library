package og

import (
	"encoding/json"
	"time"
)

// TransactionData represents 0G transaction data
type TransactionData struct {
	To       string `json:"to"`
	Value    string `json:"value"`
	Data     string `json:"data"`
	Nonce    uint64 `json:"nonce"`
	GasLimit uint64 `json:"gas_limit"`
	GasPrice string `json:"gas_price"`
}

// BuildTransaction builds a 0G transaction from data
func BuildTransaction(data TransactionData) ([]byte, error) {
	tx := map[string]interface{}{
		"to":        data.To,
		"value":     data.Value,
		"data":      data.Data,
		"nonce":     data.Nonce,
		"gas_limit": data.GasLimit,
		"gas_price": data.GasPrice,
		"timestamp": time.Now().Unix(),
	}

	return json.Marshal(tx)
}

// SerializeTransaction serializes a transaction for signing
// This creates a deterministic serialization of only the transaction data fields
// (to, value, data, nonce, gas_limit, gas_price) for signing purposes.
// The serialization must be deterministic to ensure the same transaction produces
// the same signature.
// Note: This function uses helper functions from plugin.go (getString, getUint64)
// to extract transaction fields in a consistent way.
func SerializeTransaction(tx map[string]interface{}) ([]byte, error) {
	// Extract only the transaction data fields (exclude metadata like ID, Chain, Type, Timestamp)
	// Use helper functions to ensure consistent field extraction
	txData := map[string]interface{}{
		"to":        extractString(tx, "to", ""),
		"value":     extractString(tx, "value", "0"),
		"data":      extractString(tx, "data", "0x"),
		"nonce":     extractUint64(tx, "nonce", 0),
		"gas_limit": extractUint64(tx, "gas_limit", 21000),
		"gas_price": extractString(tx, "gas_price", "0"),
	}
	
	// Use JSON marshaling for deterministic serialization
	// This ensures the same transaction data always produces the same bytes
	return json.Marshal(txData)
}

// Helper functions for transaction serialization (local to this file)
func extractString(m map[string]interface{}, key, defaultValue string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return defaultValue
}

func extractUint64(m map[string]interface{}, key string, defaultValue uint64) uint64 {
	if v, ok := m[key].(float64); ok {
		return uint64(v)
	}
	if v, ok := m[key].(uint64); ok {
		return v
	}
	if v, ok := m[key].(int64); ok {
		return uint64(v)
	}
	return defaultValue
}



