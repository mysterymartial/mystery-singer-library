package sui

import (
	"encoding/json"
	_ "fmt"
	"time"
)

// TransactionData represents Sui transaction data
type TransactionData struct {
	Kind      string `json:"kind"`
	Sender    string `json:"sender"`
	Recipient string `json:"recipient,omitempty"`
	Amount    string `json:"amount,omitempty"`
	GasBudget string `json:"gas_budget,omitempty"`
	ObjectID  string `json:"object_id,omitempty"`
}

// BuildTransaction builds a Sui transaction from data
func BuildTransaction(data TransactionData) ([]byte, error) {
	tx := map[string]interface{}{
		"kind":      data.Kind,
		"sender":    data.Sender,
		"timestamp": time.Now().Unix(),
	}

	if data.Recipient != "" {
		tx["recipient"] = data.Recipient
	}

	if data.Amount != "" {
		tx["amount"] = data.Amount
	}

	if data.GasBudget != "" {
		tx["gas_budget"] = data.GasBudget
	}

	if data.ObjectID != "" {
		tx["object_id"] = data.ObjectID
	}

	return json.Marshal(tx)
}

// SerializeTransaction serializes a transaction for signing
// Note: Sui uses BCS (Binary Canonical Serialization) for transaction encoding
// This JSON serialization is for internal use. For actual Sui network communication,
// transactions should be serialized using BCS format as per Sui protocol.
func SerializeTransaction(tx map[string]interface{}) ([]byte, error) {
	// For now, use JSON marshaling for internal representation
	// In production, convert to BCS format before signing/broadcasting
	return json.Marshal(tx)
}
