package og

import (
	"encoding/json"
	"fmt"
	"time"
)

// AIMetadata represents AI metadata for 0G storage
type AIMetadata struct {
	Model   string                 `json:"model"`
	Prompt  string                 `json:"prompt"`
	Version string                 `json:"version"`
	Size    int64                  `json:"size"`
	Extra   map[string]interface{} `json:"extra,omitempty"`
}

// StorageBlob represents a blob stored on 0G DA
type StorageBlob struct {
	CID         string                 `json:"cid"`
	Data        []byte                 `json:"data"`
	ContentType string                 `json:"content_type"`
	AIMetadata  *AIMetadata            `json:"ai_metadata,omitempty"`
	Metadata    map[string]interface{} `json:"metadata"`
	Timestamp   time.Time              `json:"timestamp"`
}

// Note: StoreBlob and QueryStorage are implemented in client_web.go and client_mcu.go
// These functions are kept for backward compatibility but are deprecated.
// Use the plugin's storeBlob and queryStorage methods instead.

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



