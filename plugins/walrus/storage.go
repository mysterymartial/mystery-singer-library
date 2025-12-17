package walrus

import (
	"encoding/json"
	"fmt"
	"time"
)

// StorageBlob represents a blob stored on Walrus
type StorageBlob struct {
	CID         string                 `json:"cid"`
	Data        []byte                 `json:"data"`
	ContentType string                 `json:"content_type"`
	Metadata    map[string]interface{} `json:"metadata"`
	Timestamp   time.Time              `json:"timestamp"`
}

// StoreRequest represents a store request
type StoreRequest struct {
	Data        []byte
	ContentType string
	Metadata    map[string]interface{}
}

// Note: StoreBlob and RetrieveBlob are implemented in client_web.go and client_mcu.go
// These functions are kept for backward compatibility but are deprecated.
// Use the plugin's storeBlob and retrieveBlob methods instead.

// SerializeBlob serializes a blob for storage
func SerializeBlob(blob *StorageBlob) ([]byte, error) {
	return json.Marshal(blob)
}

// DeserializeBlob deserializes a blob from storage
func DeserializeBlob(data []byte) (*StorageBlob, error) {
	var blob StorageBlob
	if err := json.Unmarshal(data, &blob); err != nil {
		return nil, fmt.Errorf("failed to unmarshal blob: %w", err)
	}
	return &blob, nil
}



