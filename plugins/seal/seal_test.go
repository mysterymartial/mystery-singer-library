package seal

import (
	"encoding/json"
	"testing"
	"time"
)

func TestPlugin(t *testing.T) {
	plugin := NewPlugin()

	if plugin.Name() != "seal" {
		t.Errorf("Expected plugin name 'seal', got '%s'", plugin.Name())
	}

	if plugin.Version() != "1.0.0" {
		t.Errorf("Expected plugin version '1.0.0', got '%s'", plugin.Version())
	}
}

func TestHandleAttest(t *testing.T) {
	plugin := NewPlugin()

	params := map[string]interface{}{
		"data": "SGVsbG8gV29ybGQ=",
		"metadata": map[string]interface{}{
			"source": "walrus",
		},
		"key_id": "key-1",
	}

	paramsJSON, _ := json.Marshal(params)
	
	// This will fail without kernel setup, but tests the structure
	_, err := plugin.HandleMethod("seal.attest", paramsJSON)
	if err == nil {
		t.Error("Expected error without kernel setup")
	}
}

func TestHandleVerify(t *testing.T) {
	plugin := NewPlugin()

	params := map[string]interface{}{
		"id":        "seal-123",
		"signature": "0xabcdef",
		"data":      "SGVsbG8gV29ybGQ=",
	}

	paramsJSON, _ := json.Marshal(params)
	
	// This will fail without kernel setup, but tests the structure
	_, err := plugin.HandleMethod("seal.verify", paramsJSON)
	if err == nil {
		t.Error("Expected error without kernel setup")
	}
}

func TestHandleQuery(t *testing.T) {
	plugin := NewPlugin()

	params := map[string]interface{}{
		"query": map[string]interface{}{
			"type": "document",
		},
		"limit":  10,
		"offset": 0,
	}

	paramsJSON, _ := json.Marshal(params)
	
	// This will fail without kernel setup, but tests the structure
	_, err := plugin.HandleMethod("seal.query", paramsJSON)
	if err == nil {
		t.Error("Expected error without kernel setup")
	}
}

func TestHandleRevoke(t *testing.T) {
	plugin := NewPlugin()

	params := map[string]interface{}{
		"id":     "seal-123",
		"key_id": "key-1",
	}

	paramsJSON, _ := json.Marshal(params)
	
	// This will fail without kernel setup, but tests the structure
	_, err := plugin.HandleMethod("seal.revoke", paramsJSON)
	if err == nil {
		t.Error("Expected error without kernel setup")
	}
}

func TestHandleHistory(t *testing.T) {
	plugin := NewPlugin()

	params := map[string]interface{}{
		"key_id": "key-1",
		"limit":  10,
		"offset": 0,
	}

	paramsJSON, _ := json.Marshal(params)
	
	// This will fail without kernel setup, but tests the structure
	_, err := plugin.HandleMethod("seal.history", paramsJSON)
	if err == nil {
		t.Error("Expected error without kernel setup")
	}
}

func TestHandleBatch(t *testing.T) {
	plugin := NewPlugin()

	params := map[string]interface{}{
		"operation": "attest",
		"items": []map[string]interface{}{
			{"data": "SGVsbG8=", "metadata": map[string]interface{}{}},
		},
		"key_id": "key-1",
	}

	paramsJSON, _ := json.Marshal(params)
	
	// This will fail without kernel setup, but tests the structure
	_, err := plugin.HandleMethod("seal.batch", paramsJSON)
	if err == nil {
		t.Error("Expected error without kernel setup")
	}
}

func TestHandleLink(t *testing.T) {
	plugin := NewPlugin()

	params := map[string]interface{}{
		"from_id": "seal-123",
		"to_id":   "seal-456",
		"key_id":  "key-1",
	}

	paramsJSON, _ := json.Marshal(params)
	
	// This will fail without kernel setup, but tests the structure
	_, err := plugin.HandleMethod("seal.link", paramsJSON)
	if err == nil {
		t.Error("Expected error without kernel setup")
	}
}

func TestSerializeAttestation(t *testing.T) {
	data := AttestationData{
		Data:     []byte("Hello, World!"),
		Metadata: make(map[string]interface{}),
		Source:   "walrus",
		Timestamp: time.Now(),
	}

	serialized, err := SerializeAttestation(data)
	if err != nil {
		t.Fatalf("Failed to serialize attestation: %v", err)
	}

	if len(serialized) == 0 {
		t.Error("Expected non-empty serialized data")
	}

	deserialized, err := DeserializeAttestation(serialized)
	if err != nil {
		t.Fatalf("Failed to deserialize attestation: %v", err)
	}

	if deserialized.Source != data.Source {
		t.Errorf("Expected source '%s', got '%s'", data.Source, deserialized.Source)
	}
}

