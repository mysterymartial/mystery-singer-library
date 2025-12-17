package sui

import (
	"encoding/json"
	"testing"
)

func TestPlugin(t *testing.T) {
	plugin := NewPlugin()

	if plugin.Name() != "sui" {
		t.Errorf("Expected plugin name 'sui', got '%s'", plugin.Name())
	}

	if plugin.Version() != "1.0.0" {
		t.Errorf("Expected plugin version '1.0.0', got '%s'", plugin.Version())
	}
}

func TestHandleSign(t *testing.T) {
	plugin := NewPlugin()

	params := map[string]interface{}{
		"transaction": map[string]interface{}{
			"kind":      "transfer",
			"sender":    "0x123",
			"recipient": "0x456",
			"amount":    "1000000000",
		},
		"key_id": "key-1",
	}

	paramsJSON, _ := json.Marshal(params)
	
	// This will fail without kernel setup, but tests the structure
	_, err := plugin.HandleMethod("sui.sign", paramsJSON)
	if err == nil {
		t.Error("Expected error without kernel setup")
	}
}

func TestHandleBroadcast(t *testing.T) {
	plugin := NewPlugin()

	params := map[string]interface{}{
		"signature": "0xabcdef",
		"transaction": map[string]interface{}{
			"kind":      "transfer",
			"sender":    "0x123",
			"recipient": "0x456",
			"amount":    "1000000000",
		},
	}

	paramsJSON, _ := json.Marshal(params)
	
	// This will fail without kernel setup, but tests the structure
	_, err := plugin.HandleMethod("sui.broadcast", paramsJSON)
	if err == nil {
		t.Error("Expected error without kernel setup")
	}
}

func TestHandleQuery(t *testing.T) {
	plugin := NewPlugin()

	params := map[string]interface{}{
		"query": map[string]interface{}{
			"type": "object",
		},
		"limit": 10,
	}

	paramsJSON, _ := json.Marshal(params)
	
	// This will fail without kernel setup, but tests the structure
	_, err := plugin.HandleMethod("sui.query", paramsJSON)
	if err == nil {
		t.Error("Expected error without kernel setup")
	}
}

func TestHandleGetTransaction(t *testing.T) {
	plugin := NewPlugin()

	params := map[string]interface{}{
		"digest": "0x1234567890abcdef",
	}

	paramsJSON, _ := json.Marshal(params)
	
	// This will fail without kernel setup, but tests the structure
	_, err := plugin.HandleMethod("sui.getTransaction", paramsJSON)
	if err == nil {
		t.Error("Expected error without kernel setup")
	}
}

func TestHandleGetTransactions(t *testing.T) {
	plugin := NewPlugin()

	params := map[string]interface{}{
		"address": "0x1234567890abcdef",
		"limit":   10,
	}

	paramsJSON, _ := json.Marshal(params)
	
	// This will fail without kernel setup, but tests the structure
	_, err := plugin.HandleMethod("sui.getTransactions", paramsJSON)
	if err == nil {
		t.Error("Expected error without kernel setup")
	}
}

func TestHandleGetBalance(t *testing.T) {
	plugin := NewPlugin()

	params := map[string]interface{}{
		"address": "0x1234567890abcdef",
	}

	paramsJSON, _ := json.Marshal(params)
	
	// This will fail without kernel setup, but tests the structure
	_, err := plugin.HandleMethod("sui.getBalance", paramsJSON)
	if err == nil {
		t.Error("Expected error without kernel setup")
	}
}

func TestHandleGetOwnedObjects(t *testing.T) {
	plugin := NewPlugin()

	params := map[string]interface{}{
		"address": "0x1234567890abcdef",
		"limit":   10,
	}

	paramsJSON, _ := json.Marshal(params)
	
	// This will fail without kernel setup, but tests the structure
	_, err := plugin.HandleMethod("sui.getOwnedObjects", paramsJSON)
	if err == nil {
		t.Error("Expected error without kernel setup")
	}
}

func TestBuildTransaction(t *testing.T) {
	data := TransactionData{
		Kind:      "transfer",
		Sender:    "0x123",
		Recipient: "0x456",
		Amount:    "1000000000",
		GasBudget: "10000000",
	}

	tx, err := BuildTransaction(data)
	if err != nil {
		t.Fatalf("Failed to build transaction: %v", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(tx, &result); err != nil {
		t.Fatalf("Failed to unmarshal transaction: %v", err)
	}

	if result["kind"] != "transfer" {
		t.Errorf("Expected kind 'transfer', got '%v'", result["kind"])
	}
}




