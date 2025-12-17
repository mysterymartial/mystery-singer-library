// +build tinygo

package xdc

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"time"
)

// initClients initializes XDC Chain client for MCU builds (TinyGo)
// Uses direct HTTP/JSON-RPC calls instead of SDK packages
func (p *Plugin) initClients(rpcURL string) error {
	// For MCU builds, we use direct HTTP/JSON-RPC calls instead of SDK
	// This avoids TinyGo compatibility issues with SDK packages
	
	// Initialize HTTP client for JSON-RPC calls
	p.httpClient = &http.Client{
		Timeout: 30 * time.Second,
	}
	
	p.rpcURL = rpcURL
	
	return nil
}

// broadcastTransactionImpl broadcasts transaction using direct JSON-RPC (MCU)
// XDC Network uses standard Ethereum JSON-RPC: eth_sendRawTransaction
func (p *Plugin) broadcastTransactionImpl(tx map[string]interface{}, signature string, rawTx string) (string, error) {
	if p.httpClient == nil {
		return "", fmt.Errorf("HTTP client not initialized")
	}
	httpClient, ok := p.httpClient.(*http.Client)
	if !ok || httpClient == nil {
		return "", fmt.Errorf("HTTP client not initialized")
	}
	
	// If rawTx is provided, use it directly
	if rawTx != "" {
		return p.sendRawTransaction(rawTx)
	}
	
	// Otherwise, construct RLP-encoded signed transaction from tx and signature
	// XDC Network uses RLP-encoded transactions (EVM-compatible with EIP-155)
	
	// Get transaction fields
	toStr := getString(tx, "to", "")
	valueStr := getString(tx, "value", "0x0")
	dataStr := getString(tx, "data", "0x")
	nonce := getUint64(tx, "nonce", 0)
	gasLimit := getUint64(tx, "gas_limit", 21000)
	gasPriceStr := getString(tx, "gas_price", "0x0")
	chainID := getUint64(tx, "chain_id", 50) // Default to mainnet
	
	// Convert hex strings to big.Int
	gasPrice := new(big.Int)
	if _, ok := gasPrice.SetString(gasPriceStr, 0); !ok {
		return "", fmt.Errorf("invalid gas price: %s", gasPriceStr)
	}
	
	value := new(big.Int)
	if _, ok := value.SetString(valueStr, 0); !ok {
		return "", fmt.Errorf("invalid value: %s", valueStr)
	}
	
	// Convert address to bytes
	toBytes, err := AddressToBytes(toStr)
	if err != nil {
		return "", fmt.Errorf("invalid to address: %w", err)
	}
	
	// Convert data to bytes
	dataBytes, err := HexToBytes(dataStr)
	if err != nil {
		return "", fmt.Errorf("invalid data: %w", err)
	}
	
	// Decode signature (Ed25519 signature is 64 bytes)
	sigBytes, err := hex.DecodeString(signature[2:]) // Remove 0x prefix
	if err != nil {
		return "", fmt.Errorf("failed to decode signature: %w", err)
	}
	
	if len(sigBytes) < 64 {
		return "", fmt.Errorf("invalid signature length: expected 64 bytes, got %d", len(sigBytes))
	}
	
	// Split signature into r and s (32 bytes each)
	r := new(big.Int).SetBytes(sigBytes[:32])
	s := new(big.Int).SetBytes(sigBytes[32:64])
	
	// Calculate v (recovery ID) for EIP-155
	// v = chainID * 2 + 35 + recovery_id
	// For Ed25519, we use recovery_id = 0 (can be adjusted based on key recovery)
	recoveryID := uint64(0)
	v := chainID*2 + 35 + recoveryID
	
	// Encode signed transaction with v, r, s values
	rawTxBytes, err := EncodeSignedTransaction(nonce, gasPrice, gasLimit, toBytes, value, dataBytes, chainID, v, r, s)
	if err != nil {
		return "", fmt.Errorf("failed to encode signed transaction: %w", err)
	}
	
	// Convert to hex string
	rawTxHex := fmt.Sprintf("0x%x", rawTxBytes)
	
	return p.sendRawTransaction(rawTxHex)
}

// sendRawTransaction sends a raw transaction to XDC Network
func (p *Plugin) sendRawTransaction(rawTx string) (string, error) {
	httpClient := p.httpClient.(*http.Client)
	
	// Build JSON-RPC request
	jsonrpcReq := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "eth_sendRawTransaction",
		"params":  []interface{}{rawTx},
	}
	
	// Marshal request
	reqBody, err := json.Marshal(jsonrpcReq)
	if err != nil {
		return "", fmt.Errorf("failed to marshal JSON-RPC request: %w", err)
	}
	
	// Send JSON-RPC request
	resp, err := httpClient.Post(p.rpcURL, "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return "", fmt.Errorf("failed to send JSON-RPC request: %w", err)
	}
	defer resp.Body.Close()
	
	// Parse JSON-RPC response
	var jsonrpcResp struct {
		JSONRPC string `json:"jsonrpc"`
		ID      int    `json:"id"`
		Result  string `json:"result"`
		Error   *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&jsonrpcResp); err != nil {
		return "", fmt.Errorf("failed to decode JSON-RPC response: %w", err)
	}
	
	// Check for errors
	if jsonrpcResp.Error != nil {
		return "", fmt.Errorf("JSON-RPC error: %s (code: %d)", jsonrpcResp.Error.Message, jsonrpcResp.Error.Code)
	}
	
	return jsonrpcResp.Result, nil
}

// getBalanceImpl gets the balance of an address using XDC Chain JSON-RPC
func (p *Plugin) getBalanceImpl(address string, block string) (string, error) {
	httpClient := p.httpClient.(*http.Client)
	
	// Build JSON-RPC request
	jsonrpcReq := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "eth_getBalance",
		"params":  []interface{}{address, block},
	}
	
	// Marshal request
	reqBody, err := json.Marshal(jsonrpcReq)
	if err != nil {
		return "", fmt.Errorf("failed to marshal JSON-RPC request: %w", err)
	}
	
	// Send JSON-RPC request
	resp, err := httpClient.Post(p.rpcURL, "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return "", fmt.Errorf("failed to send JSON-RPC request: %w", err)
	}
	defer resp.Body.Close()
	
	// Parse JSON-RPC response
	var jsonrpcResp struct {
		JSONRPC string `json:"jsonrpc"`
		ID      int    `json:"id"`
		Result  string `json:"result"`
		Error   *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&jsonrpcResp); err != nil {
		return "", fmt.Errorf("failed to decode JSON-RPC response: %w", err)
	}
	
	// Check for errors
	if jsonrpcResp.Error != nil {
		return "", fmt.Errorf("JSON-RPC error: %s (code: %d)", jsonrpcResp.Error.Message, jsonrpcResp.Error.Code)
	}
	
	return jsonrpcResp.Result, nil
}

// getTransactionCountImpl gets the transaction count (nonce) of an address using XDC Chain JSON-RPC
func (p *Plugin) getTransactionCountImpl(address string, block string) (uint64, error) {
	httpClient := p.httpClient.(*http.Client)
	
	// Build JSON-RPC request
	jsonrpcReq := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "eth_getTransactionCount",
		"params":  []interface{}{address, block},
	}
	
	// Marshal request
	reqBody, err := json.Marshal(jsonrpcReq)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal JSON-RPC request: %w", err)
	}
	
	// Send JSON-RPC request
	resp, err := httpClient.Post(p.rpcURL, "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return 0, fmt.Errorf("failed to send JSON-RPC request: %w", err)
	}
	defer resp.Body.Close()
	
	// Parse JSON-RPC response
	var jsonrpcResp struct {
		JSONRPC string `json:"jsonrpc"`
		ID      int    `json:"id"`
		Result  string `json:"result"`
		Error   *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&jsonrpcResp); err != nil {
		return 0, fmt.Errorf("failed to decode JSON-RPC response: %w", err)
	}
	
	// Check for errors
	if jsonrpcResp.Error != nil {
		return 0, fmt.Errorf("JSON-RPC error: %s (code: %d)", jsonrpcResp.Error.Message, jsonrpcResp.Error.Code)
	}
	
	// Parse hex result to uint64
	nonce := new(big.Int)
	nonce.SetString(jsonrpcResp.Result[2:], 16) // Remove 0x prefix
	
	return nonce.Uint64(), nil
}

// getTransactionReceiptImpl gets the transaction receipt using XDC Chain JSON-RPC
func (p *Plugin) getTransactionReceiptImpl(txHash string) (map[string]interface{}, error) {
	httpClient := p.httpClient.(*http.Client)
	
	// Build JSON-RPC request
	jsonrpcReq := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "eth_getTransactionReceipt",
		"params":  []interface{}{txHash},
	}
	
	// Marshal request
	reqBody, err := json.Marshal(jsonrpcReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal JSON-RPC request: %w", err)
	}
	
	// Send JSON-RPC request
	resp, err := httpClient.Post(p.rpcURL, "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to send JSON-RPC request: %w", err)
	}
	defer resp.Body.Close()
	
	// Parse JSON-RPC response
	var jsonrpcResp struct {
		JSONRPC string                 `json:"jsonrpc"`
		ID      int                    `json:"id"`
		Result  map[string]interface{} `json:"result"`
		Error   *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&jsonrpcResp); err != nil {
		return nil, fmt.Errorf("failed to decode JSON-RPC response: %w", err)
	}
	
	// Check for errors
	if jsonrpcResp.Error != nil {
		return nil, fmt.Errorf("JSON-RPC error: %s (code: %d)", jsonrpcResp.Error.Message, jsonrpcResp.Error.Code)
	}
	
	return jsonrpcResp.Result, nil
}

