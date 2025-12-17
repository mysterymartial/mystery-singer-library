package sui

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/comm"
	"github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
)

// Plugin implements the Sui plugin
type Plugin struct {
	config     map[string]interface{}
	kernel     *core.Kernel
	rpcURL     string
	jrpcClient *comm.JRPCClient
}

// NewPlugin creates a new Sui plugin
func NewPlugin() *Plugin {
	return &Plugin{
		config: make(map[string]interface{}),
	}
}

// Name returns the plugin name
func (p *Plugin) Name() string {
	return "sui"
}

// Version returns the plugin version
func (p *Plugin) Version() string {
	return "1.0.0"
}

// Initialize initializes the plugin
func (p *Plugin) Initialize(config map[string]interface{}) error {
	p.config = config

	// Get RPC URL from config or environment
	p.rpcURL = getString(config, "rpc_url", "https://fullnode.mainnet.sui.io:443")

	// Initialize JRPC client for Sui network communication
	p.jrpcClient = comm.NewJRPCClient(p.rpcURL)

	return nil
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
	case "sui.sign":
		return p.handleSign(params)
	case "sui.broadcast":
		return p.handleBroadcast(params)
	case "sui.query":
		return p.handleQuery(params)
	case "sui.getTransaction":
		return p.handleGetTransaction(params)
	case "sui.getTransactions":
		return p.handleGetTransactions(params)
	case "sui.getBalance":
		return p.handleGetBalance(params)
	case "sui.getOwnedObjects":
		return p.handleGetOwnedObjects(params)
	default:
		return nil, fmt.Errorf("unknown method: %s", method)
	}
}

// handleSign handles sui.sign method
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

// handleBroadcast handles sui.broadcast method
func (p *Plugin) handleBroadcast(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		Signature   string                 `json:"signature"`
		Transaction map[string]interface{} `json:"transaction"`
	}

	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	// Broadcast transaction using JRPC client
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

// buildTransaction builds a Sui transaction
func (p *Plugin) buildTransaction(data map[string]interface{}) (*core.Transaction, error) {
	tx := &core.Transaction{
		ID:        generateID(),
		Chain:     "sui",
		Type:      getString(data, "kind", "transfer"),
		Data:      data,
		Timestamp: time.Now(),
	}

	return tx, nil
}

// signTransaction signs a Sui transaction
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

	// Serialize transaction
	txData, err := json.Marshal(tx)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal transaction: %w", err)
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

// broadcastTransaction broadcasts a signed transaction using JRPC client
func (p *Plugin) broadcastTransaction(tx map[string]interface{}, signature string) (string, error) {
	if p.jrpcClient == nil {
		return "", fmt.Errorf("JRPC client not initialized")
	}

	// Build Sui transaction for JRPC
	suiTx := map[string]interface{}{
		"data":         tx,
		"txSignatures": []string{signature},
	}

	// Build JRPC params
	params := []interface{}{
		suiTx,
		map[string]interface{}{
			"showEffects": true,
			"showEvents":  true,
		},
	}

	// Call Sui network using JRPC client
	result, err := p.jrpcClient.Call("sui_executeTransactionBlock", params)
	if err != nil {
		return "", fmt.Errorf("failed to broadcast transaction via JRPC: %w", err)
	}

	// Parse result
	var txResult struct {
		Digest string `json:"digest"`
	}

	if err := json.Unmarshal(result, &txResult); err != nil {
		return "", fmt.Errorf("failed to unmarshal transaction result: %w", err)
	}

	// Return transaction digest
	if txResult.Digest == "" {
		return "", fmt.Errorf("empty transaction digest in response")
	}

	return txResult.Digest, nil
}

// handleQuery handles sui.query method
func (p *Plugin) handleQuery(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		Query map[string]interface{} `json:"query"`
		Limit int                    `json:"limit,omitempty"`
	}

	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	if req.Limit == 0 {
		req.Limit = 50
	}

	// Query Sui network
	results, err := p.querySui(req.Query, req.Limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query: %w", err)
	}

	result := struct {
		Items []map[string]interface{} `json:"items"`
		Total int                      `json:"total"`
	}{
		Items: results,
		Total: len(results),
	}

	return json.Marshal(result)
}

// handleGetTransaction handles sui.getTransaction method
func (p *Plugin) handleGetTransaction(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		Digest string `json:"digest"`
	}

	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	// Get transaction details
	tx, err := p.getTransaction(req.Digest)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}

	return json.Marshal(tx)
}

// handleGetTransactions handles sui.getTransactions method
func (p *Plugin) handleGetTransactions(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		Address string `json:"address"`
		Limit   int    `json:"limit,omitempty"`
		Cursor  string `json:"cursor,omitempty"`
	}

	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	if req.Limit == 0 {
		req.Limit = 50
	}

	// Get transaction history
	transactions, err := p.getTransactions(req.Address, req.Limit, req.Cursor)
	if err != nil {
		return nil, fmt.Errorf("failed to get transactions: %w", err)
	}

	result := struct {
		Transactions []map[string]interface{} `json:"transactions"`
		NextCursor   string                   `json:"next_cursor,omitempty"`
		HasNext      bool                     `json:"has_next"`
	}{
		Transactions: transactions,
		HasNext:      len(transactions) == req.Limit,
	}

	return json.Marshal(result)
}

// handleGetBalance handles sui.getBalance method
func (p *Plugin) handleGetBalance(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		Address  string `json:"address"`
		CoinType string `json:"coin_type,omitempty"`
	}

	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	// Get balance
	balance, err := p.getBalance(req.Address, req.CoinType)
	if err != nil {
		return nil, fmt.Errorf("failed to get balance: %w", err)
	}

	return json.Marshal(balance)
}

// handleGetOwnedObjects handles sui.getOwnedObjects method
func (p *Plugin) handleGetOwnedObjects(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		Address string `json:"address"`
		Limit   int    `json:"limit,omitempty"`
		Cursor  string `json:"cursor,omitempty"`
	}

	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	if req.Limit == 0 {
		req.Limit = 50
	}

	// Get owned objects
	objects, err := p.getOwnedObjects(req.Address, req.Limit, req.Cursor)
	if err != nil {
		return nil, fmt.Errorf("failed to get owned objects: %w", err)
	}

	result := struct {
		Objects    []map[string]interface{} `json:"objects"`
		NextCursor string                   `json:"next_cursor,omitempty"`
		HasNext    bool                     `json:"has_next"`
	}{
		Objects: objects,
		HasNext: len(objects) == req.Limit,
	}

	return json.Marshal(result)
}

// querySui queries Sui network using query parameters
func (p *Plugin) querySui(query map[string]interface{}, limit int) ([]map[string]interface{}, error) {
	if p.jrpcClient == nil {
		return nil, fmt.Errorf("JRPC client not initialized")
	}

	params := []interface{}{
		query,
		limit,
	}

	result, err := p.jrpcClient.Call("sui_queryObjects", params)
	if err != nil {
		return nil, fmt.Errorf("failed to query via JRPC: %w", err)
	}

	var queryResult struct {
		Data []map[string]interface{} `json:"data"`
	}

	if err := json.Unmarshal(result, &queryResult); err != nil {
		return nil, fmt.Errorf("failed to unmarshal query result: %w", err)
	}

	return queryResult.Data, nil
}

// getTransaction gets a transaction by digest
func (p *Plugin) getTransaction(digest string) (map[string]interface{}, error) {
	if p.jrpcClient == nil {
		return nil, fmt.Errorf("JRPC client not initialized")
	}

	params := []interface{}{
		digest,
		map[string]interface{}{
			"showInput":         true,
			"showEffects":       true,
			"showEvents":        true,
			"showObjectChanges": true,
		},
	}

	result, err := p.jrpcClient.Call("sui_getTransactionBlock", params)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction via JRPC: %w", err)
	}

	var txResult map[string]interface{}
	if err := json.Unmarshal(result, &txResult); err != nil {
		return nil, fmt.Errorf("failed to unmarshal transaction result: %w", err)
	}

	return txResult, nil
}

// getTransactions gets transaction history for an address
func (p *Plugin) getTransactions(address string, limit int, cursor string) ([]map[string]interface{}, error) {
	if p.jrpcClient == nil {
		return nil, fmt.Errorf("JRPC client not initialized")
	}

	params := map[string]interface{}{
		"address": address,
		"limit":   limit,
	}

	if cursor != "" {
		params["cursor"] = cursor
	}

	result, err := p.jrpcClient.Call("sui_queryTransactionBlocks", params)
	if err != nil {
		return nil, fmt.Errorf("failed to get transactions via JRPC: %w", err)
	}

	var txResult struct {
		Data       []map[string]interface{} `json:"data"`
		NextCursor string                   `json:"nextCursor,omitempty"`
	}

	if err := json.Unmarshal(result, &txResult); err != nil {
		return nil, fmt.Errorf("failed to unmarshal transactions result: %w", err)
	}

	return txResult.Data, nil
}

// getBalance gets balance for an address
func (p *Plugin) getBalance(address, coinType string) (map[string]interface{}, error) {
	if p.jrpcClient == nil {
		return nil, fmt.Errorf("JRPC client not initialized")
	}

	params := []interface{}{address}
	if coinType != "" {
		params = append(params, coinType)
	}

	result, err := p.jrpcClient.Call("sui_getBalance", params)
	if err != nil {
		return nil, fmt.Errorf("failed to get balance via JRPC: %w", err)
	}

	var balanceResult map[string]interface{}
	if err := json.Unmarshal(result, &balanceResult); err != nil {
		return nil, fmt.Errorf("failed to unmarshal balance result: %w", err)
	}

	return balanceResult, nil
}

// getOwnedObjects gets owned objects for an address
func (p *Plugin) getOwnedObjects(address string, limit int, cursor string) ([]map[string]interface{}, error) {
	if p.jrpcClient == nil {
		return nil, fmt.Errorf("JRPC client not initialized")
	}

	params := map[string]interface{}{
		"address": address,
		"limit":   limit,
	}

	if cursor != "" {
		params["cursor"] = cursor
	}

	result, err := p.jrpcClient.Call("sui_getOwnedObjects", params)
	if err != nil {
		return nil, fmt.Errorf("failed to get owned objects via JRPC: %w", err)
	}

	var objectsResult struct {
		Data       []map[string]interface{} `json:"data"`
		NextCursor string                   `json:"nextCursor,omitempty"`
	}

	if err := json.Unmarshal(result, &objectsResult); err != nil {
		return nil, fmt.Errorf("failed to unmarshal objects result: %w", err)
	}

	return objectsResult.Data, nil
}

// Helper functions
func generateID() string {
	return fmt.Sprintf("0x%x", make([]byte, 32))
}

func getString(m map[string]interface{}, key, defaultValue string) string {
	if v, ok := m[key].(string); ok {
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
