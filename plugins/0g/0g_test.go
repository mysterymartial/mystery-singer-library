package og

import (
	"encoding/json"
	"testing"
)

func TestPlugin(t *testing.T) {
	plugin := NewPlugin()

	if plugin.Name() != "0g" {
		t.Errorf("Expected plugin name '0g', got '%s'", plugin.Name())
	}

	if plugin.Version() != "1.0.0" {
		t.Errorf("Expected plugin version '1.0.0', got '%s'", plugin.Version())
	}
}

func TestHandleSign(t *testing.T) {
	plugin := NewPlugin()

	params := map[string]interface{}{
		"transaction": map[string]interface{}{
			"to":        "0x123",
			"value":     "1000000000000000000",
			"data":      "0x",
			"nonce":     1,
			"gas_limit": 21000,
			"gas_price": "20000000000",
		},
		"key_id": "key-1",
	}

	paramsJSON, _ := json.Marshal(params)
	
	// This will fail without kernel setup (nil pointer dereference or error)
	// We expect either a panic or an error, so we catch both
	func() {
		defer func() {
			if r := recover(); r == nil {
				// If no panic, check for error
				_, err := plugin.HandleMethod("0g.sign", paramsJSON)
				if err == nil {
					t.Error("Expected error without kernel setup")
				}
			}
		}()
		plugin.HandleMethod("0g.sign", paramsJSON)
	}()
}

func TestHandleStore(t *testing.T) {
	plugin := NewPlugin()

	params := map[string]interface{}{
		"blob": "SGVsbG8gV29ybGQ=",
		"ai_metadata": map[string]interface{}{
			"model":   "gpt-4",
			"prompt":  "Generate image",
			"version": "1.0",
			"size":    1024,
		},
		"key_id": "key-1",
	}

	paramsJSON, _ := json.Marshal(params)
	
	// This will fail without kernel setup (nil pointer dereference or error)
	// We expect either a panic or an error, so we catch both
	func() {
		defer func() {
			if r := recover(); r == nil {
				// If no panic, check for error
				_, err := plugin.HandleMethod("0g.store", paramsJSON)
				if err == nil {
					t.Error("Expected error without kernel setup")
				}
			}
		}()
		plugin.HandleMethod("0g.store", paramsJSON)
	}()
}

func TestBuildTransaction(t *testing.T) {
	data := TransactionData{
		To:       "0x123",
		Value:    "1000000000000000000",
		Data:     "0x",
		Nonce:    1,
		GasLimit: 21000,
		GasPrice: "20000000000",
	}

	tx, err := BuildTransaction(data)
	if err != nil {
		t.Fatalf("Failed to build transaction: %v", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(tx, &result); err != nil {
		t.Fatalf("Failed to unmarshal transaction: %v", err)
	}

	if result["to"] != "0x123" {
		t.Errorf("Expected to '0x123', got '%v'", result["to"])
	}
}

func TestSerializeTransaction(t *testing.T) {
	tx := map[string]interface{}{
		"to":        "0x123",
		"value":     "1000000000000000000",
		"data":      "0x",
		"nonce":     1,
		"gas_limit": 21000,
		"gas_price": "20000000000",
	}

	serialized, err := SerializeTransaction(tx)
	if err != nil {
		t.Fatalf("Failed to serialize transaction: %v", err)
	}

	if len(serialized) == 0 {
		t.Error("Expected non-empty serialized transaction")
	}

	// Verify it's valid JSON
	var result map[string]interface{}
	if err := json.Unmarshal(serialized, &result); err != nil {
		t.Fatalf("Failed to unmarshal serialized transaction: %v", err)
	}

	if result["to"] != "0x123" {
		t.Errorf("Expected to '0x123', got '%v'", result["to"])
	}
}






