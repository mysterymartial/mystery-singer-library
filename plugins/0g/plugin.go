package og

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
)

// Plugin implements the 0G Chain plugin
type Plugin struct {
	config     map[string]interface{}
	kernel     *core.Kernel
	httpClient interface{} // *http.Client for both web and MCU (uses JSON-RPC)
	rpcURL     string
	storageURL string
}

// NewPlugin creates a new 0G Chain plugin
func NewPlugin() *Plugin {
	return &Plugin{
		config: make(map[string]interface{}),
	}
}

// Name returns the plugin name
func (p *Plugin) Name() string {
	return "0g"
}

// Version returns the plugin version
func (p *Plugin) Version() string {
	return "1.0.0"
}

// Initialize initializes the plugin
func (p *Plugin) Initialize(config map[string]interface{}) error {
	p.config = config

	// Get RPC and Storage URLs from config
	rpcURL := getString(config, "rpc_url", "https://rpc.0g.ai")
	storageURL := getString(config, "storage_url", "https://storage.0g.ai")

	p.rpcURL = rpcURL
	p.storageURL = storageURL

	// Initialize clients (different implementation for web vs MCU)
	return p.initClients(rpcURL, storageURL)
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
	case "0g.sign":
		return p.handleSign(params)
	case "0g.broadcast":
		return p.handleBroadcast(params)
	case "0g.store":
		return p.handleStore(params)
	case "0g.query":
		return p.handleQuery(params)
	default:
		return nil, fmt.Errorf("unknown method: %s", method)
	}
}

// handleSign handles 0g.sign method
func (p *Plugin) handleSign(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		Transaction map[string]interface{} `json:"transaction"`
		KeyID       string                 `json:"key_id"`
	}

	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	// Build transaction
	tx, err := p.buildTransaction(req.Transaction)
	if err != nil {
		return nil, fmt.Errorf("failed to build transaction: %w", err)
	}

	// Sign transaction
	signedTx, err := p.signTransaction(tx, req.KeyID)
	if err != nil {
		return nil, fmt.Errorf("failed to sign transaction: %w", err)
	}

	result := struct {
		Transaction map[string]interface{} `json:"transaction"`
		Signature   string                 `json:"signature"`
		PublicKey   string                 `json:"public_key"`
	}{
		Transaction: signedTx.Transaction.Data,
		Signature:   signedTx.Signature,
		PublicKey:   signedTx.PublicKey,
	}

	return json.Marshal(result)
}

// handleBroadcast handles 0g.broadcast method
func (p *Plugin) handleBroadcast(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		Signature   string                 `json:"signature"`
		Transaction map[string]interface{} `json:"transaction"`
	}

	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	// Broadcast transaction
	txHash, err := p.broadcastTransaction(req.Transaction, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("failed to broadcast transaction: %w", err)
	}

	result := struct {
		TxHash string `json:"tx_hash"`
	}{
		TxHash: txHash,
	}

	return json.Marshal(result)
}

// handleStore handles 0g.store method
func (p *Plugin) handleStore(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		Blob       string                 `json:"blob"`
		AIMetadata map[string]interface{} `json:"ai_metadata"`
		KeyID      string                 `json:"key_id"`
	}

	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	// Decode base64 blob
	blob, err := decodeBase64(req.Blob)
	if err != nil {
		return nil, fmt.Errorf("failed to decode blob: %w", err)
	}

	// Store on 0G DA
	cid, err := p.storeBlob(blob, req.AIMetadata, req.KeyID)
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

// handleQuery handles 0g.query method
func (p *Plugin) handleQuery(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		CID             string `json:"cid"`
		IncludeMetadata bool   `json:"include_metadata"`
	}

	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	// Query 0G storage
	blob, err := p.queryStorage(req.CID, req.IncludeMetadata)
	if err != nil {
		return nil, fmt.Errorf("failed to query storage: %w", err)
	}

	result := struct {
		CID         string                 `json:"cid"`
		Data        string                 `json:"data,omitempty"`
		Metadata    map[string]interface{} `json:"metadata,omitempty"`
		ContentType string                 `json:"content_type,omitempty"`
	}{
		CID:         blob.CID,
		ContentType: blob.ContentType,
	}

	if req.IncludeMetadata {
		result.Metadata = blob.Metadata
	}

	if len(blob.Data) > 0 {
		result.Data = encodeBase64(blob.Data)
	}

	return json.Marshal(result)
}

// buildTransaction builds a 0G transaction
func (p *Plugin) buildTransaction(data map[string]interface{}) (*core.Transaction, error) {
	tx := &core.Transaction{
		ID:        generateID(),
		Chain:     "0g",
		Type:      getString(data, "type", "transfer"),
		Data:      data,
		Timestamp: time.Now(),
	}

	return tx, nil
}

// signTransaction signs a 0G transaction
func (p *Plugin) signTransaction(tx *core.Transaction, keyID string) (*core.SignedTransaction, error) {
	// Get key pair from enclave
	enclave := p.kernel.GetEnclave()
	keyPair, err := enclave.GetKeyPair(keyID)
	if err != nil {
		return nil, fmt.Errorf("failed to get key pair: %w", err)
	}

	// Serialize transaction data for signing (only transaction fields, not metadata)
	// This ensures deterministic signing - same transaction data = same signature
	txData, err := SerializeTransaction(tx.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to serialize transaction: %w", err)
	}

	// Sign using crypto layer
	signature, err := signWithKey(txData, keyID, p.kernel)
	if err != nil {
		return nil, fmt.Errorf("failed to sign: %w", err)
	}

	signedTx := &core.SignedTransaction{
		Transaction: *tx,
		Signature:   fmt.Sprintf("0x%x", signature),
		PublicKey:   fmt.Sprintf("0x%x", keyPair.PublicKey),
		Timestamp:   time.Now(),
	}

	return signedTx, nil
}

// broadcastTransaction broadcasts a signed transaction using 0G Chain SDK or JSON-RPC
func (p *Plugin) broadcastTransaction(tx map[string]interface{}, signature string) (string, error) {
	// Use conditional compilation - web uses SDK, MCU uses JSON-RPC
	// Implementation is in client_web.go (SDK) or client_mcu.go (JSON-RPC)
	return p.broadcastTransactionImpl(tx, signature)
}

// storeBlob stores a blob on 0G DA using 0G Storage SDK or JSON-RPC
func (p *Plugin) storeBlob(blob []byte, aiMetadata map[string]interface{}, keyID string) (string, error) {
	// Use conditional compilation - web uses SDK, MCU uses JSON-RPC
	return p.storeBlobImpl(blob, aiMetadata, keyID)
}

// queryStorage queries 0G storage using 0G Storage SDK or JSON-RPC
func (p *Plugin) queryStorage(cid string, includeMetadata bool) (*core.StorageBlob, error) {
	// Use conditional compilation - web uses SDK, MCU uses JSON-RPC
	return p.queryStorageImpl(cid, includeMetadata)
}

// Helper functions
func generateID() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return fmt.Sprintf("0x%x", b)
}

func generateCID() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return fmt.Sprintf("Qm%s", base64.RawURLEncoding.EncodeToString(b))
}

func getString(m map[string]interface{}, key, defaultValue string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return defaultValue
}

func getUint64(m map[string]interface{}, key string, defaultValue uint64) uint64 {
	if v, ok := m[key].(float64); ok {
		return uint64(v)
	}
	if v, ok := m[key].(uint64); ok {
		return v
	}
	return defaultValue
}

func getInt64(m map[string]interface{}, key string, defaultValue int64) int64 {
	if v, ok := m[key].(float64); ok {
		return int64(v)
	}
	if v, ok := m[key].(int64); ok {
		return v
	}
	return defaultValue
}

func signWithKey(data []byte, keyID string, kernel *core.Kernel) ([]byte, error) {
	// Get enclave and sign using its Sign method
	enclave := kernel.GetEnclave()
	signature, err := enclave.Sign(keyID, data)
	if err != nil {
		return nil, fmt.Errorf("failed to sign: %w", err)
	}

	return signature, nil
}

func decodeBase64(s string) ([]byte, error) { return base64.StdEncoding.DecodeString(s) }

func encodeBase64(data []byte) string { return base64.StdEncoding.EncodeToString(data) }
