package seal

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
)

// Plugin implements the Seal plugin
type Plugin struct {
	config      map[string]interface{}
	kernel      *core.Kernel
	rpcURL      string
	sealClient  interface{} // JRPC client for both web and MCU (Seal uses Sui network)
}

func getString(m map[string]interface{}, key, defaultValue string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return defaultValue
}

// NewPlugin creates a new Seal plugin
func NewPlugin() *Plugin {
	return &Plugin{
		config: make(map[string]interface{}),
	}
}

// Name returns the plugin name
func (p *Plugin) Name() string {
	return "seal"
}

// Version returns the plugin version
func (p *Plugin) Version() string {
	return "1.0.0"
}

// Initialize initializes the plugin
func (p *Plugin) Initialize(config map[string]interface{}) error {
	p.config = config
	
	// Get RPC URL from config (Seal uses Sui network)
	p.rpcURL = getString(config, "rpc_url", "https://fullnode.mainnet.sui.io:443")
	
	// Initialize client (different implementation for web vs MCU)
	return p.initClient(p.rpcURL)
}

// SetKernel sets the kernel reference
func (p *Plugin) SetKernel(kernel *core.Kernel) {
	p.kernel = kernel
}

// Shutdown shuts down the plugin
func (p *Plugin) Shutdown() error {
	return nil
}

// HandleMethod handles JSON-RPC methods
func (p *Plugin) HandleMethod(method string, params json.RawMessage) (json.RawMessage, error) {
	switch method {
	case "seal.attest":
		return p.handleAttest(params)
	case "seal.verify":
		return p.handleVerify(params)
	case "seal.query":
		return p.handleQuery(params)
	case "seal.revoke":
		return p.handleRevoke(params)
	case "seal.history":
		return p.handleHistory(params)
	case "seal.batch":
		return p.handleBatch(params)
	case "seal.link":
		return p.handleLink(params)
	default:
		return nil, fmt.Errorf("unknown method: %s", method)
	}
}

// handleAttest handles seal.attest method
func (p *Plugin) handleAttest(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		Data     string                 `json:"data"`
		Metadata map[string]interface{} `json:"metadata"`
		KeyID    string                 `json:"key_id"`
	}

	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	// Decode base64 data
	data, err := decodeBase64(req.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to decode data: %w", err)
	}

	// Create attestation
	attestation, err := p.createAttestation(data, req.Metadata, req.KeyID)
	if err != nil {
		return nil, fmt.Errorf("failed to create attestation: %w", err)
	}

	result := struct {
		ID        string `json:"id"`
		Signature string `json:"signature"`
		Timestamp string `json:"timestamp"`
	}{
		ID:        attestation.ID,
		Signature: attestation.Signature,
		Timestamp: attestation.Timestamp.Format(time.RFC3339),
	}

	return json.Marshal(result)
}

// handleVerify handles seal.verify method
func (p *Plugin) handleVerify(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		ID        string `json:"id"`
		Signature string `json:"signature"`
		Data      string `json:"data"`
	}

	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	// Verify attestation
	valid, err := p.verifyAttestation(req.ID, req.Signature, req.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to verify attestation: %w", err)
	}

	result := struct {
		Valid bool `json:"valid"`
	}{
		Valid: valid,
	}

	return json.Marshal(result)
}

// handleQuery handles seal.query method
func (p *Plugin) handleQuery(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		Query   map[string]interface{} `json:"query"`
		Limit  int                     `json:"limit,omitempty"`
		Offset  int                     `json:"offset,omitempty"`
	}

	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	if req.Limit == 0 {
		req.Limit = 100
	}

	// Query attestations
	results, err := p.queryAttestations(req.Query, req.Limit, req.Offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query attestations: %w", err)
	}

	result := struct {
		Items  []map[string]interface{} `json:"items"`
		Total  int                      `json:"total"`
		Limit  int                      `json:"limit"`
		Offset int                      `json:"offset"`
	}{
		Items:  results,
		Total:  len(results),
		Limit:  req.Limit,
		Offset: req.Offset,
	}

	return json.Marshal(result)
}

// handleRevoke handles seal.revoke method
func (p *Plugin) handleRevoke(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		ID    string `json:"id"`
		KeyID string `json:"key_id"`
	}

	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	// Revoke attestation
	revoked, err := p.revokeAttestation(req.ID, req.KeyID)
	if err != nil {
		return nil, fmt.Errorf("failed to revoke attestation: %w", err)
	}

	result := struct {
		ID      string `json:"id"`
		Revoked bool   `json:"revoked"`
	}{
		ID:      req.ID,
		Revoked: revoked,
	}

	return json.Marshal(result)
}

// handleHistory handles seal.history method
func (p *Plugin) handleHistory(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		KeyID  string `json:"key_id"`
		Limit  int    `json:"limit,omitempty"`
		Offset int    `json:"offset,omitempty"`
	}

	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	if req.Limit == 0 {
		req.Limit = 100
	}

	// Get attestation history
	history, err := p.getAttestationHistory(req.KeyID, req.Limit, req.Offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get attestation history: %w", err)
	}

	result := struct {
		Items  []map[string]interface{} `json:"items"`
		Total  int                      `json:"total"`
		Limit  int                      `json:"limit"`
		Offset int                      `json:"offset"`
	}{
		Items:  history,
		Total:  len(history),
		Limit:  req.Limit,
		Offset: req.Offset,
	}

	return json.Marshal(result)
}

// handleBatch handles seal.batch method
func (p *Plugin) handleBatch(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		Operation string                   `json:"operation"` // "attest", "verify", "revoke"
		Items     []map[string]interface{} `json:"items"`
		KeyID     string                   `json:"key_id"`
	}

	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	// Execute batch operation
	results, err := p.batchOperation(req.Operation, req.Items, req.KeyID)
	if err != nil {
		return nil, fmt.Errorf("failed to execute batch operation: %w", err)
	}

	result := struct {
		Operation string                   `json:"operation"`
		Results   []map[string]interface{} `json:"results"`
		Count     int                      `json:"count"`
	}{
		Operation: req.Operation,
		Results:   results,
		Count:     len(results),
	}

	return json.Marshal(result)
}

// handleLink handles seal.link method
func (p *Plugin) handleLink(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		FromID string `json:"from_id"`
		ToID   string `json:"to_id"`
		KeyID  string `json:"key_id"`
	}

	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	// Link attestations
	linked, err := p.linkAttestations(req.FromID, req.ToID, req.KeyID)
	if err != nil {
		return nil, fmt.Errorf("failed to link attestations: %w", err)
	}

	result := struct {
		FromID string `json:"from_id"`
		ToID   string `json:"to_id"`
		Linked bool   `json:"linked"`
	}{
		FromID: req.FromID,
		ToID:   req.ToID,
		Linked: linked,
	}

	return json.Marshal(result)
}

// createAttestation creates a Seal attestation
func (p *Plugin) createAttestation(data []byte, metadata map[string]interface{}, keyID string) (*core.Attestation, error) {
	if p.kernel == nil {
		return nil, fmt.Errorf("kernel not set")
	}
	// Get enclave to sign the attestation
	enclave := p.kernel.GetEnclave()
	if enclave == nil {
		return nil, fmt.Errorf("enclave not initialized")
	}
	
	// Create attestation data
	attestationData := map[string]interface{}{
		"data":     base64.StdEncoding.EncodeToString(data),
		"metadata": metadata,
		"timestamp": time.Now().Unix(),
	}
	
	// Serialize for signing
	attestationBytes, err := json.Marshal(attestationData)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal attestation: %w", err)
	}
	
	// Sign the attestation
	signature, err := enclave.Sign(keyID, attestationBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to sign attestation: %w", err)
	}
	
	return &core.Attestation{
		ID:        generateID(),
		Data:      data,
		Metadata:  metadata,
		Signature: fmt.Sprintf("0x%x", signature),
		Timestamp: time.Now(),
	}, nil
}

// verifyAttestation verifies a Seal attestation using Sui SDK or JRPC
func (p *Plugin) verifyAttestation(id, signature, data string) (bool, error) {
	// Use conditional compilation - web uses Sui SDK, MCU uses JRPC
	return p.verifyAttestationImpl(id, signature, data)
}

// queryAttestations queries attestations using query parameters
func (p *Plugin) queryAttestations(query map[string]interface{}, limit, offset int) ([]map[string]interface{}, error) {
	// Use conditional compilation
	return p.queryAttestationsImpl(query, limit, offset)
}

// revokeAttestation revokes an attestation
func (p *Plugin) revokeAttestation(id, keyID string) (bool, error) {
	// Use conditional compilation
	return p.revokeAttestationImpl(id, keyID)
}

// getAttestationHistory gets attestation history for a key
func (p *Plugin) getAttestationHistory(keyID string, limit, offset int) ([]map[string]interface{}, error) {
	// Use conditional compilation
	return p.getAttestationHistoryImpl(keyID, limit, offset)
}

// batchOperation executes batch operations on Seal
func (p *Plugin) batchOperation(operation string, items []map[string]interface{}, keyID string) ([]map[string]interface{}, error) {
	// Use conditional compilation
	return p.batchOperationImpl(operation, items, keyID)
}

// linkAttestations links related attestations
func (p *Plugin) linkAttestations(fromID, toID, keyID string) (bool, error) {
	// Use conditional compilation
	return p.linkAttestationsImpl(fromID, toID, keyID)
}

// Helper functions
func generateID() string {
	return fmt.Sprintf("seal-%d", time.Now().UnixNano())
}


func decodeBase64(s string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(s)
}



