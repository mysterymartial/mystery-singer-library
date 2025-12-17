package seal

import (
	"encoding/json"
	"fmt"
	"time"
)

// AttestationData represents Seal attestation data
type AttestationData struct {
	Data     []byte                 `json:"data"`
	Metadata map[string]interface{} `json:"metadata"`
	Source   string                 `json:"source"`
	Timestamp time.Time            `json:"timestamp"`
}

// Note: CreateAttestation and VerifyAttestation are implemented in plugin.go
// These functions are kept for backward compatibility but are deprecated.
// Use the plugin's createAttestation and verifyAttestation methods instead.

// SerializeAttestation serializes an attestation
func SerializeAttestation(data AttestationData) ([]byte, error) {
	return json.Marshal(data)
}

// DeserializeAttestation deserializes an attestation
func DeserializeAttestation(data []byte) (*AttestationData, error) {
	var attestation AttestationData
	if err := json.Unmarshal(data, &attestation); err != nil {
		return nil, fmt.Errorf("failed to unmarshal attestation: %w", err)
	}
	return &attestation, nil
}



