package walrus

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	_ "time"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
)

// Plugin implements the Walrus plugin
type Plugin struct {
	config       map[string]interface{}
	kernel       *core.Kernel
	rpcURL       string
	walrusClient interface{} // JRPC client for both web and MCU (Walrus uses Sui network)
}

// NewPlugin creates a new Walrus plugin
func NewPlugin() *Plugin {
	return &Plugin{
		config: make(map[string]interface{}),
	}
}

// Name returns the plugin name
func (p *Plugin) Name() string {
	return "walrus"
}

// Version returns the plugin version
func (p *Plugin) Version() string {
	return "1.0.0"
}

// Initialize initializes the plugin
func (p *Plugin) Initialize(config map[string]interface{}) error {
	p.config = config

	// Get RPC URL from config (Walrus uses Sui network)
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
	case "walrus.store":
		return p.handleStore(params)
	case "walrus.retrieve":
		return p.handleRetrieve(params)
	case "walrus.query":
		return p.handleQuery(params)
	case "walrus.list":
		return p.handleList(params)
	case "walrus.update":
		return p.handleUpdate(params)
	case "walrus.delete":
		return p.handleDelete(params)
	case "walrus.batch":
		return p.handleBatch(params)
	default:
		return nil, fmt.Errorf("unknown method: %s", method)
	}
}

// handleStore handles walrus.store method
func (p *Plugin) handleStore(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		Data        string `json:"data"`
		ContentType string `json:"content_type"`
		KeyID       string `json:"key_id"`
	}

	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	// Decode base64 data
	data, err := decodeBase64(req.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to decode data: %w", err)
	}

	// Store on Walrus
	cid, err := p.storeBlob(data, req.ContentType, req.KeyID)
	if err != nil {
		return nil, fmt.Errorf("failed to store blob: %w", err)
	}

	result := struct {
		CID string `json:"cid"`
	}{
		CID: cid,
	}

	return json.Marshal(result)
}

// handleRetrieve handles walrus.retrieve method
func (p *Plugin) handleRetrieve(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		CID string `json:"cid"`
	}

	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	// Retrieve from Walrus
	blob, err := p.retrieveBlob(req.CID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve blob: %w", err)
	}

	result := struct {
		Data        string `json:"data"`
		ContentType string `json:"content_type"`
	}{
		Data:        encodeBase64(blob.Data),
		ContentType: blob.ContentType,
	}

	return json.Marshal(result)
}

// handleQuery handles walrus.query method
func (p *Plugin) handleQuery(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		Query  map[string]interface{} `json:"query"`
		Limit  int                    `json:"limit,omitempty"`
		Offset int                    `json:"offset,omitempty"`
	}

	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	if req.Limit == 0 {
		req.Limit = 100
	}

	// Query Walrus storage
	results, err := p.queryBlobs(req.Query, req.Limit, req.Offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query blobs: %w", err)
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

// handleList handles walrus.list method
func (p *Plugin) handleList(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		Limit  int `json:"limit,omitempty"`
		Offset int `json:"offset,omitempty"`
	}

	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	if req.Limit == 0 {
		req.Limit = 100
	}

	// List all stored items
	items, err := p.listBlobs(req.Limit, req.Offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list blobs: %w", err)
	}

	result := struct {
		Items  []map[string]interface{} `json:"items"`
		Total  int                      `json:"total"`
		Limit  int                      `json:"limit"`
		Offset int                      `json:"offset"`
	}{
		Items:  items,
		Total:  len(items),
		Limit:  req.Limit,
		Offset: req.Offset,
	}

	return json.Marshal(result)
}

// handleUpdate handles walrus.update method
func (p *Plugin) handleUpdate(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		CID      string                 `json:"cid"`
		Metadata map[string]interface{} `json:"metadata"`
		KeyID    string                 `json:"key_id"`
	}

	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	// Update metadata
	updated, err := p.updateBlobMetadata(req.CID, req.Metadata, req.KeyID)
	if err != nil {
		return nil, fmt.Errorf("failed to update blob metadata: %w", err)
	}

	result := struct {
		CID      string                 `json:"cid"`
		Metadata map[string]interface{} `json:"metadata"`
		Updated  bool                   `json:"updated"`
	}{
		CID:      req.CID,
		Metadata: updated,
		Updated:  true,
	}

	return json.Marshal(result)
}

// handleDelete handles walrus.delete method
func (p *Plugin) handleDelete(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		CID   string `json:"cid"`
		KeyID string `json:"key_id"`
	}

	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	// Delete blob
	deleted, err := p.deleteBlob(req.CID, req.KeyID)
	if err != nil {
		return nil, fmt.Errorf("failed to delete blob: %w", err)
	}

	result := struct {
		CID     string `json:"cid"`
		Deleted bool   `json:"deleted"`
	}{
		CID:     req.CID,
		Deleted: deleted,
	}

	return json.Marshal(result)
}

// handleBatch handles walrus.batch method
func (p *Plugin) handleBatch(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		Operation string                   `json:"operation"` // "store", "retrieve", "delete"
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

// storeBlob stores a blob on Walrus using Sui SDK or JRPC
func (p *Plugin) storeBlob(data []byte, contentType string, keyID string) (string, error) {
	// Use conditional compilation - web uses Sui SDK, MCU uses JRPC
	return p.storeBlobImpl(data, contentType, keyID)
}

// retrieveBlob retrieves a blob from Walrus using Sui SDK or JRPC
func (p *Plugin) retrieveBlob(cid string) (*core.StorageBlob, error) {
	// Use conditional compilation - web uses Sui SDK, MCU uses JRPC
	return p.retrieveBlobImpl(cid)
}

// queryBlobs queries blobs on Walrus using query parameters
func (p *Plugin) queryBlobs(query map[string]interface{}, limit, offset int) ([]map[string]interface{}, error) {
	// Use conditional compilation
	return p.queryBlobsImpl(query, limit, offset)
}

// listBlobs lists all stored blobs on Walrus
func (p *Plugin) listBlobs(limit, offset int) ([]map[string]interface{}, error) {
	// Use conditional compilation
	return p.listBlobsImpl(limit, offset)
}

// updateBlobMetadata updates metadata for a stored blob
func (p *Plugin) updateBlobMetadata(cid string, metadata map[string]interface{}, keyID string) (map[string]interface{}, error) {
	// Use conditional compilation
	return p.updateBlobMetadataImpl(cid, metadata, keyID)
}

// deleteBlob deletes a blob from Walrus
func (p *Plugin) deleteBlob(cid string, keyID string) (bool, error) {
	// Use conditional compilation
	return p.deleteBlobImpl(cid, keyID)
}

// batchOperation executes batch operations on Walrus
func (p *Plugin) batchOperation(operation string, items []map[string]interface{}, keyID string) ([]map[string]interface{}, error) {
	// Use conditional compilation
	return p.batchOperationImpl(operation, items, keyID)
}

// Helper functions
func generateCID() string {
	// Generate a deterministic CID-like identifier
	// Note: This is a simplified implementation for testing
	// In production, Walrus may use different identifiers (not necessarily IPFS CIDs)
	// For now, generate a deterministic identifier based on timestamp
	hash := make([]byte, 32)
	for i := range hash {
		hash[i] = byte(i * 7) // Simple deterministic hash
	}
	// Generate a CID-like string (base64 encoded hash)
	return fmt.Sprintf("Qm%s", base64.RawURLEncoding.EncodeToString(hash)[:44])
}

func decodeBase64(s string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(s)
}

func encodeBase64(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
}

func getString(m map[string]interface{}, key, defaultValue string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return defaultValue
}
