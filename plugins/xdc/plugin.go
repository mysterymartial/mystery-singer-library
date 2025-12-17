package xdc

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"time"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
)

// Plugin implements the XDC Chain plugin
type Plugin struct {
	config      map[string]interface{}
	kernel      *core.Kernel
	chainClient interface{} // *client.Client for web, nil for MCU
	httpClient  interface{} // *http.Client for MCU, nil for web
	rpcURL      string
}

// NewPlugin creates a new XDC Chain plugin
func NewPlugin() *Plugin {
	return &Plugin{
		config: make(map[string]interface{}),
	}
}

// Name returns the plugin name
func (p *Plugin) Name() string {
	return "xdc"
}

// Version returns the plugin version
func (p *Plugin) Version() string {
	return "1.0.0"
}

// Initialize initializes the plugin
func (p *Plugin) Initialize(config map[string]interface{}) error {
	p.config = config

	// Get RPC URL from config
	// XDC Network mainnet: https://rpc.xinfin.network
	// XDC Network apothem testnet: https://rpc.apothem.network
	rpcURL := getString(config, "rpc_url", "https://rpc.xinfin.network")

	p.rpcURL = rpcURL

	// Initialize clients (different implementation for web vs MCU)
	return p.initClients(rpcURL)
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
	case "xdc.sign":
		return p.handleSign(params)
	case "xdc.broadcast":
		return p.handleBroadcast(params)
	case "xdc.getBalance":
		return p.handleGetBalance(params)
	case "xdc.getTransactionCount":
		return p.handleGetTransactionCount(params)
	case "xdc.getTransactionReceipt":
		return p.handleGetTransactionReceipt(params)
	default:
		return nil, fmt.Errorf("unknown method: %s", method)
	}
}

// handleSign handles xdc.sign method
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
		RawTx       string                 `json:"raw_tx,omitempty"`
	}{
		Transaction: signedTx.Transaction.Data,
		Signature:   signedTx.Signature,
		PublicKey:   signedTx.PublicKey,
	}

	return json.Marshal(result)
}

// handleBroadcast handles xdc.broadcast method
func (p *Plugin) handleBroadcast(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		Signature   string                 `json:"signature"`
		Transaction map[string]interface{} `json:"transaction"`
		RawTx       string                 `json:"raw_tx,omitempty"`
	}

	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	// Broadcast transaction
	txHash, err := p.broadcastTransaction(req.Transaction, req.Signature, req.RawTx)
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

// handleGetBalance handles xdc.getBalance method
func (p *Plugin) handleGetBalance(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		Address string `json:"address"`
		Block   string `json:"block,omitempty"` // "latest", "earliest", "pending", or block number
	}

	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	if req.Block == "" {
		req.Block = "latest"
	}

	// Get balance
	balance, err := p.getBalance(req.Address, req.Block)
	if err != nil {
		return nil, fmt.Errorf("failed to get balance: %w", err)
	}

	result := struct {
		Address string `json:"address"`
		Balance string `json:"balance"`
		Block   string `json:"block"`
	}{
		Address: req.Address,
		Balance: balance,
		Block:   req.Block,
	}

	return json.Marshal(result)
}

// handleGetTransactionCount handles xdc.getTransactionCount method
func (p *Plugin) handleGetTransactionCount(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		Address string `json:"address"`
		Block   string `json:"block,omitempty"` // "latest", "earliest", "pending", or block number
	}

	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	if req.Block == "" {
		req.Block = "latest"
	}

	// Get transaction count (nonce)
	nonce, err := p.getTransactionCount(req.Address, req.Block)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction count: %w", err)
	}

	result := struct {
		Address string `json:"address"`
		Nonce   uint64 `json:"nonce"`
		Block   string `json:"block"`
	}{
		Address: req.Address,
		Nonce:   nonce,
		Block:   req.Block,
	}

	return json.Marshal(result)
}

// handleGetTransactionReceipt handles xdc.getTransactionReceipt method
func (p *Plugin) handleGetTransactionReceipt(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		TxHash string `json:"tx_hash"`
	}

	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	// Get transaction receipt
	receipt, err := p.getTransactionReceipt(req.TxHash)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction receipt: %w", err)
	}

	return json.Marshal(receipt)
}

// buildTransaction builds an XDC transaction
func (p *Plugin) buildTransaction(data map[string]interface{}) (*core.Transaction, error) {
	tx := &core.Transaction{
		ID:        generateID(),
		Chain:     "xdc",
		Type:      getString(data, "type", "transfer"),
		Data:      data,
		Timestamp: time.Now(),
	}

	return tx, nil
}

// signTransaction signs an XDC transaction using EIP-155 format
func (p *Plugin) signTransaction(tx *core.Transaction, keyID string) (*core.SignedTransaction, error) {
	if p.kernel == nil {
		return nil, fmt.Errorf("kernel not set")
	}
	// Get key pair from enclave
	enclave := p.kernel.GetEnclave()
	if enclave == nil {
		return nil, fmt.Errorf("enclave not initialized")
	}
	keyPair, err := enclave.GetKeyPair(keyID)
	if err != nil {
		return nil, fmt.Errorf("failed to get key pair: %w", err)
	}

	// Extract transaction fields
	nonce := getUint64(tx.Data, "nonce", 0)
	gasPriceStr := getString(tx.Data, "gas_price", "0x0")
	gasLimit := getUint64(tx.Data, "gas_limit", 21000)
	toStr := getString(tx.Data, "to", "")
	valueStr := getString(tx.Data, "value", "0x0")
	dataStr := getString(tx.Data, "data", "0x")
	chainID := getUint64(tx.Data, "chain_id", 50) // Default to mainnet

	// Convert hex strings to big.Int
	gasPrice := new(big.Int)
	if _, ok := gasPrice.SetString(gasPriceStr, 0); !ok {
		return nil, fmt.Errorf("invalid gas price: %s", gasPriceStr)
	}

	value := new(big.Int)
	if _, ok := value.SetString(valueStr, 0); !ok {
		return nil, fmt.Errorf("invalid value: %s", valueStr)
	}

	// Convert address to bytes
	toBytes, err := AddressToBytes(toStr)
	if err != nil {
		return nil, fmt.Errorf("invalid to address: %w", err)
	}

	// Convert data to bytes
	dataBytes, err := HexToBytes(dataStr)
	if err != nil {
		return nil, fmt.Errorf("invalid data: %w", err)
	}

	// Encode transaction for signing (EIP-155 format)
	txData, err := EncodeTransaction(nonce, gasPrice, gasLimit, toBytes, value, dataBytes, chainID)
	if err != nil {
		return nil, fmt.Errorf("failed to encode transaction: %w", err)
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

// broadcastTransaction broadcasts a signed transaction using XDC Chain JSON-RPC
func (p *Plugin) broadcastTransaction(tx map[string]interface{}, signature string, rawTx string) (string, error) {
	// Use conditional compilation - web uses SDK, MCU uses JSON-RPC
	// Implementation is in client_web.go (SDK) or client_mcu.go (JSON-RPC)
	return p.broadcastTransactionImpl(tx, signature, rawTx)
}

// getBalance gets the balance of an address using XDC Chain JSON-RPC
func (p *Plugin) getBalance(address string, block string) (string, error) {
	// Use conditional compilation
	return p.getBalanceImpl(address, block)
}

// getTransactionCount gets the transaction count (nonce) of an address using XDC Chain JSON-RPC
func (p *Plugin) getTransactionCount(address string, block string) (uint64, error) {
	// Use conditional compilation
	return p.getTransactionCountImpl(address, block)
}

// getTransactionReceipt gets the transaction receipt using XDC Chain JSON-RPC
func (p *Plugin) getTransactionReceipt(txHash string) (map[string]interface{}, error) {
	// Use conditional compilation
	return p.getTransactionReceiptImpl(txHash)
}

// Helper functions
func generateID() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return fmt.Sprintf("0x%x", b)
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
	if kernel == nil {
		return nil, fmt.Errorf("kernel not set")
	}
	enclave := kernel.GetEnclave()
	if enclave == nil {
		return nil, fmt.Errorf("enclave not initialized")
	}
	signature, err := enclave.Sign(keyID, data)
	if err != nil {
		return nil, fmt.Errorf("failed to sign: %w", err)
	}

	return signature, nil
}

func decodeBase64(s string) ([]byte, error) { return base64.StdEncoding.DecodeString(s) }

func encodeBase64(data []byte) string { return base64.StdEncoding.EncodeToString(data) }
