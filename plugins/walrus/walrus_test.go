package walrus

import (
	"encoding/json"
	"testing"
	"time"
)

func TestPlugin(t *testing.T) {
	plugin := NewPlugin()

	if plugin.Name() != "walrus" {
		t.Errorf("Expected plugin name 'walrus', got '%s'", plugin.Name())
	}

	if plugin.Version() != "1.0.0" {
		t.Errorf("Expected plugin version '1.0.0', got '%s'", plugin.Version())
	}
}

func TestHandleStore(t *testing.T) {
	plugin := NewPlugin()

	params := map[string]interface{}{
		"data":         "SGVsbG8gV29ybGQ=",
		"content_type": "text/plain",
		"key_id":       "key-1",
	}

	paramsJSON, _ := json.Marshal(params)
	
	// This will fail without kernel setup, but tests the structure
	_, err := plugin.HandleMethod("walrus.store", paramsJSON)
	if err == nil {
		t.Error("Expected error without kernel setup")
	}
}

func TestHandleRetrieve(t *testing.T) {
	plugin := NewPlugin()

	params := map[string]interface{}{
		"cid": "QmTest123",
	}

	paramsJSON, _ := json.Marshal(params)
	
	// This will fail without kernel setup, but tests the structure
	_, err := plugin.HandleMethod("walrus.retrieve", paramsJSON)
	if err == nil {
		t.Error("Expected error without kernel setup")
	}
}

func TestHandleQuery(t *testing.T) {
	plugin := NewPlugin()

	params := map[string]interface{}{
		"query": map[string]interface{}{
			"content_type": "image/png",
		},
		"limit": 10,
		"offset": 0,
	}

	paramsJSON, _ := json.Marshal(params)
	
	// This will fail without kernel setup, but tests the structure
	_, err := plugin.HandleMethod("walrus.query", paramsJSON)
	if err == nil {
		t.Error("Expected error without kernel setup")
	}
}

func TestHandleList(t *testing.T) {
	plugin := NewPlugin()

	params := map[string]interface{}{
		"limit":  10,
		"offset": 0,
	}

	paramsJSON, _ := json.Marshal(params)
	
	// This will fail without kernel setup, but tests the structure
	_, err := plugin.HandleMethod("walrus.list", paramsJSON)
	if err == nil {
		t.Error("Expected error without kernel setup")
	}
}

func TestHandleUpdate(t *testing.T) {
	plugin := NewPlugin()

	params := map[string]interface{}{
		"cid": "QmTest123",
		"metadata": map[string]interface{}{
			"updated": true,
		},
		"key_id": "key-1",
	}

	paramsJSON, _ := json.Marshal(params)
	
	// This will fail without kernel setup, but tests the structure
	_, err := plugin.HandleMethod("walrus.update", paramsJSON)
	if err == nil {
		t.Error("Expected error without kernel setup")
	}
}

func TestHandleDelete(t *testing.T) {
	plugin := NewPlugin()

	params := map[string]interface{}{
		"cid":    "QmTest123",
		"key_id": "key-1",
	}

	paramsJSON, _ := json.Marshal(params)
	
	// This will fail without kernel setup, but tests the structure
	_, err := plugin.HandleMethod("walrus.delete", paramsJSON)
	if err == nil {
		t.Error("Expected error without kernel setup")
	}
}

func TestHandleBatch(t *testing.T) {
	plugin := NewPlugin()

	params := map[string]interface{}{
		"operation": "store",
		"items": []map[string]interface{}{
			{"data": "SGVsbG8=", "content_type": "text/plain"},
		},
		"key_id": "key-1",
	}

	paramsJSON, _ := json.Marshal(params)
	
	// This will fail without kernel setup, but tests the structure
	_, err := plugin.HandleMethod("walrus.batch", paramsJSON)
	if err == nil {
		t.Error("Expected error without kernel setup")
	}
}

func TestSerializeBlob(t *testing.T) {
	blob := &StorageBlob{
		CID:         "QmTest123",
		Data:        []byte("Hello, World!"),
		ContentType: "text/plain",
		Metadata:    make(map[string]interface{}),
		Timestamp:   time.Now(),
	}

	data, err := SerializeBlob(blob)
	if err != nil {
		t.Fatalf("Failed to serialize blob: %v", err)
	}

	if len(data) == 0 {
		t.Error("Expected non-empty serialized data")
	}

	deserialized, err := DeserializeBlob(data)
	if err != nil {
		t.Fatalf("Failed to deserialize blob: %v", err)
	}

	if deserialized.CID != blob.CID {
		t.Errorf("Expected CID '%s', got '%s'", blob.CID, deserialized.CID)
	}
}




