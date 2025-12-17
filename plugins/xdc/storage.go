package xdc

import (
	"encoding/json"
	"fmt"
	"time"
)

// StorageMetadata represents metadata for XDC storage operations
// XDC Network supports smart contract storage, but doesn't have a native
// decentralized storage layer like 0G. This can be used for metadata
// associated with transactions or contract interactions.
type StorageMetadata struct {
	Type      string                 `json:"type"`
	Version   string                 `json:"version"`
	Size      int64                  `json:"size"`
	Extra     map[string]interface{} `json:"extra,omitempty"`
}

// StorageBlob represents a blob stored on XDC Network
// Note: XDC doesn't have native blob storage like 0G, but this structure
// can be used for storing data references or metadata
type StorageBlob struct {
	Hash        string                 `json:"hash"`
	Data        []byte                 `json:"data"`
	ContentType string                 `json:"content_type"`
	Metadata    *StorageMetadata       `json:"metadata,omitempty"`
	Extra       map[string]interface{} `json:"extra"`
	Timestamp   time.Time              `json:"timestamp"`
}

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







