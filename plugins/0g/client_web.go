//go:build !tinygo
// +build !tinygo

package og

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
)

// initClients initializes 0G Chain and Storage clients for web/desktop builds
// Uses direct HTTP/JSON-RPC calls for consistency with MCU and to avoid external SDK dependencies
func (p *Plugin) initClients(rpcURL, storageURL string) error {
	// For web builds, we also use direct HTTP/JSON-RPC calls
	// This ensures consistency with MCU and avoids external SDK dependencies
	// The 0G SDK packages don't exist, so we use JSON-RPC for both web and MCU

	// Initialize HTTP client for JSON-RPC calls
	p.httpClient = &http.Client{
		Timeout: 30 * time.Second,
	}

	p.rpcURL = rpcURL
	p.storageURL = storageURL

	return nil
}

// broadcastTransactionImpl broadcasts transaction using direct JSON-RPC (web/desktop)
func (p *Plugin) broadcastTransactionImpl(tx map[string]interface{}, signature string) (string, error) {
	httpClient := p.httpClient.(*http.Client)
	if httpClient == nil {
		return "", fmt.Errorf("HTTP client not initialized")
	}

	// Build JSON-RPC request for 0G Chain
	jsonrpcReq := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "0g_sendRawTransaction",
		"params": []interface{}{
			map[string]interface{}{
				"transaction": tx,
				"signature":   signature,
			},
		},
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
		Result  struct {
			TxHash string `json:"tx_hash"`
		} `json:"result"`
		Error *struct {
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

	return jsonrpcResp.Result.TxHash, nil
}

// storeBlobImpl stores blob using direct JSON-RPC (web/desktop)
func (p *Plugin) storeBlobImpl(blob []byte, aiMetadata map[string]interface{}, keyID string) (string, error) {
	httpClient := p.httpClient.(*http.Client)
	if httpClient == nil {
		return "", fmt.Errorf("HTTP client not initialized")
	}

	// Encode blob as base64 for JSON-RPC
	blobBase64 := base64.StdEncoding.EncodeToString(blob)

	// Build JSON-RPC request for 0G Storage
	jsonrpcReq := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "0g_storeBlob",
		"params": map[string]interface{}{
			"blob":        blobBase64,
			"ai_metadata": aiMetadata,
		},
	}

	// Marshal request
	reqBody, err := json.Marshal(jsonrpcReq)
	if err != nil {
		return "", fmt.Errorf("failed to marshal JSON-RPC request: %w", err)
	}

	// Send JSON-RPC request
	resp, err := httpClient.Post(p.storageURL, "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return "", fmt.Errorf("failed to send JSON-RPC request: %w", err)
	}
	defer resp.Body.Close()

	// Parse JSON-RPC response
	var jsonrpcResp struct {
		JSONRPC string `json:"jsonrpc"`
		ID      int    `json:"id"`
		Result  struct {
			CID string `json:"cid"`
		} `json:"result"`
		Error *struct {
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

	return jsonrpcResp.Result.CID, nil
}

// queryStorageImpl queries storage using direct JSON-RPC (web/desktop)
func (p *Plugin) queryStorageImpl(cid string, includeMetadata bool) (*core.StorageBlob, error) {
	httpClient := p.httpClient.(*http.Client)
	if httpClient == nil {
		return nil, fmt.Errorf("HTTP client not initialized")
	}

	// Build JSON-RPC request for 0G Storage
	jsonrpcReq := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "0g_queryBlob",
		"params": map[string]interface{}{
			"cid":              cid,
			"include_metadata": includeMetadata,
		},
	}

	// Marshal request
	reqBody, err := json.Marshal(jsonrpcReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal JSON-RPC request: %w", err)
	}

	// Send JSON-RPC request
	resp, err := httpClient.Post(p.storageURL, "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to send JSON-RPC request: %w", err)
	}
	defer resp.Body.Close()

	// Parse JSON-RPC response
	var jsonrpcResp struct {
		JSONRPC string `json:"jsonrpc"`
		ID      int    `json:"id"`
		Result  struct {
			Blob     string                 `json:"blob"`
			Metadata map[string]interface{} `json:"metadata,omitempty"`
		} `json:"result"`
		Error *struct {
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

	// Decode blob from base64
	blob, err := base64.StdEncoding.DecodeString(jsonrpcResp.Result.Blob)
	if err != nil {
		return nil, fmt.Errorf("failed to decode blob: %w", err)
	}

	// Convert to core.StorageBlob format
	result := &core.StorageBlob{
		CID:         cid,
		Data:        blob,
		ContentType: "application/octet-stream",
		Metadata:    jsonrpcResp.Result.Metadata,
		Timestamp:   time.Now(),
	}

	return result, nil
}
