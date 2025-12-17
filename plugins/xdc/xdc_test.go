package xdc

import (
	"encoding/json"
	"testing"
)

func TestPlugin(t *testing.T) {
	plugin := NewPlugin()

	if plugin.Name() != "xdc" {
		t.Errorf("Expected plugin name 'xdc', got '%s'", plugin.Name())
	}

	if plugin.Version() != "1.0.0" {
		t.Errorf("Expected plugin version '1.0.0', got '%s'", plugin.Version())
	}
}

func TestHandleSign(t *testing.T) {
	plugin := NewPlugin()

	params := map[string]interface{}{
		"transaction": map[string]interface{}{
			"from":      "0x1234567890123456789012345678901234567890",
			"to":        "0x0987654321098765432109876543210987654321",
			"value":     "0x2386f26fc10000", // 0.01 XDC in hex
			"data":      "0x",
			"nonce":     1,
			"gas_limit": 21000,
			"gas_price": "0x3b9aca00", // 1 Gwei in hex
			"chain_id":  50,           // XDC mainnet
		},
		"key_id": "key-1",
	}

	paramsJSON, _ := json.Marshal(params)
	
	// This will fail without kernel setup, but tests the structure
	_, err := plugin.HandleMethod("xdc.sign", paramsJSON)
	if err == nil {
		t.Error("Expected error without kernel setup")
	}
}

func TestHandleBroadcast(t *testing.T) {
	plugin := NewPlugin()

	params := map[string]interface{}{
		"signature": "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
		"transaction": map[string]interface{}{
			"from":      "0x1234567890123456789012345678901234567890",
			"to":        "0x0987654321098765432109876543210987654321",
			"value":     "0x2386f26fc10000",
			"data":      "0x",
			"nonce":     1,
			"gas_limit": 21000,
			"gas_price": "0x3b9aca00",
			"chain_id":  50,
		},
	}

	paramsJSON, _ := json.Marshal(params)
	
	// This will fail without kernel setup, but tests the structure
	_, err := plugin.HandleMethod("xdc.broadcast", paramsJSON)
	if err == nil {
		t.Error("Expected error without kernel setup")
	}
}

func TestBuildTransaction(t *testing.T) {
	data := TransactionData{
		From:     "0x1234567890123456789012345678901234567890",
		To:       "0x0987654321098765432109876543210987654321",
		Value:    "0x2386f26fc10000",
		Data:     "0x",
		Nonce:    1,
		GasLimit: 21000,
		GasPrice: "0x3b9aca00",
		ChainID:  50,
	}

	tx, err := BuildTransaction(data)
	if err != nil {
		t.Fatalf("Failed to build transaction: %v", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(tx, &result); err != nil {
		t.Fatalf("Failed to unmarshal transaction: %v", err)
	}

	if result["to"] != "0x0987654321098765432109876543210987654321" {
		t.Errorf("Expected to '0x0987654321098765432109876543210987654321', got '%v'", result["to"])
	}
}

func TestValidateTransaction(t *testing.T) {
	validTx := TransactionData{
		From:     "0x1234567890123456789012345678901234567890",
		To:       "0x0987654321098765432109876543210987654321",
		Value:    "0x2386f26fc10000",
		Data:     "0x",
		Nonce:    1,
		GasLimit: 21000,
		GasPrice: "0x3b9aca00",
		ChainID:  50,
	}

	if err := ValidateTransaction(validTx); err != nil {
		t.Errorf("Expected valid transaction, got error: %v", err)
	}

	invalidTx := TransactionData{
		From:     "invalid",
		To:       "0x0987654321098765432109876543210987654321",
		Value:    "0x2386f26fc10000",
		Data:     "0x",
		Nonce:    1,
		GasLimit: 21000,
		GasPrice: "0x3b9aca00",
		ChainID:  50,
	}

	if err := ValidateTransaction(invalidTx); err == nil {
		t.Error("Expected error for invalid transaction")
	}
}

func TestGetChainID(t *testing.T) {
	if GetChainID("mainnet") != 50 {
		t.Errorf("Expected chain ID 50 for mainnet, got %d", GetChainID("mainnet"))
	}

	if GetChainID("apothem") != 51 {
		t.Errorf("Expected chain ID 51 for apothem, got %d", GetChainID("apothem"))
	}

	if GetChainID("testnet") != 51 {
		t.Errorf("Expected chain ID 51 for testnet, got %d", GetChainID("testnet"))
	}
}

func TestSerializeBlob(t *testing.T) {
	blob := &StorageBlob{
		Hash:        "0x1234567890abcdef",
		Data:        []byte("Hello, World!"),
		ContentType: "text/plain",
		Extra:       make(map[string]interface{}),
	}

	data, err := SerializeBlob(blob)
	if err != nil {
		t.Fatalf("Failed to serialize blob: %v", err)
	}

	if len(data) == 0 {
		t.Error("Expected non-empty serialized blob")
	}

	deserialized, err := DeserializeBlob(data)
	if err != nil {
		t.Fatalf("Failed to deserialize blob: %v", err)
	}

	if deserialized.Hash != blob.Hash {
		t.Errorf("Expected hash '%s', got '%s'", blob.Hash, deserialized.Hash)
	}
}

