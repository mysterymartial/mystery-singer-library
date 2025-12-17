//go:build !tinygo
// +build !tinygo

package ethereum

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"time"
)

// initClients initializes Ethereum client for web/desktop builds.
// Uses direct HTTP/JSON-RPC calls (same style as xdc).
func (p *Plugin) initClients(rpcURL string) error {
	p.httpClient = &http.Client{Timeout: 30 * time.Second}
	p.rpcURL = rpcURL
	return nil
}

// broadcastTransactionImpl broadcasts transaction using Ethereum JSON-RPC (eth_sendRawTransaction).
func (p *Plugin) broadcastTransactionImpl(tx map[string]interface{}, signature string, rawTx string) (string, error) {
	httpClient := p.httpClient.(*http.Client)

	if rawTx != "" {
		return p.sendRawTransaction(httpClient, rawTx)
	}
	return "", fmt.Errorf("raw_tx is required (use ethereum.sign to obtain raw_tx)")
}

func (p *Plugin) sendRawTransaction(httpClient *http.Client, rawTx string) (string, error) {
	req := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "eth_sendRawTransaction",
		"params":  []interface{}{rawTx},
	}
	reqBody, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("failed to marshal JSON-RPC request: %w", err)
	}
	resp, err := httpClient.Post(p.rpcURL, "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return "", fmt.Errorf("failed to send JSON-RPC request: %w", err)
	}
	defer resp.Body.Close()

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
	if jsonrpcResp.Error != nil {
		return "", fmt.Errorf("JSON-RPC error: %s (code: %d)", jsonrpcResp.Error.Message, jsonrpcResp.Error.Code)
	}
	return jsonrpcResp.Result, nil
}

func (p *Plugin) getBalanceImpl(address string, block string) (string, error) {
	httpClient := p.httpClient.(*http.Client)
	req := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "eth_getBalance",
		"params":  []interface{}{address, block},
	}
	reqBody, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("failed to marshal JSON-RPC request: %w", err)
	}
	resp, err := httpClient.Post(p.rpcURL, "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return "", fmt.Errorf("failed to send JSON-RPC request: %w", err)
	}
	defer resp.Body.Close()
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
	if jsonrpcResp.Error != nil {
		return "", fmt.Errorf("JSON-RPC error: %s (code: %d)", jsonrpcResp.Error.Message, jsonrpcResp.Error.Code)
	}
	return jsonrpcResp.Result, nil
}

func (p *Plugin) getTransactionCountImpl(address string, block string) (uint64, error) {
	httpClient := p.httpClient.(*http.Client)
	req := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "eth_getTransactionCount",
		"params":  []interface{}{address, block},
	}
	reqBody, err := json.Marshal(req)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal JSON-RPC request: %w", err)
	}
	resp, err := httpClient.Post(p.rpcURL, "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return 0, fmt.Errorf("failed to send JSON-RPC request: %w", err)
	}
	defer resp.Body.Close()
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
	if jsonrpcResp.Error != nil {
		return 0, fmt.Errorf("JSON-RPC error: %s (code: %d)", jsonrpcResp.Error.Message, jsonrpcResp.Error.Code)
	}
	nonce := new(big.Int)
	nonce.SetString(jsonrpcResp.Result[2:], 16)
	return nonce.Uint64(), nil
}

func (p *Plugin) getTransactionReceiptImpl(txHash string) (map[string]interface{}, error) {
	httpClient := p.httpClient.(*http.Client)
	req := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "eth_getTransactionReceipt",
		"params":  []interface{}{txHash},
	}
	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal JSON-RPC request: %w", err)
	}
	resp, err := httpClient.Post(p.rpcURL, "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to send JSON-RPC request: %w", err)
	}
	defer resp.Body.Close()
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
	if jsonrpcResp.Error != nil {
		return nil, fmt.Errorf("JSON-RPC error: %s (code: %d)", jsonrpcResp.Error.Message, jsonrpcResp.Error.Code)
	}
	return jsonrpcResp.Result, nil
}


