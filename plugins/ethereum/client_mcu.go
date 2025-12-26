//go:build tinygo
// +build tinygo

package ethereum

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"time"
)

// initClients initializes Ethereum client for MCU builds (TinyGo).
// Uses direct HTTP/JSON-RPC calls (same as web) for consistency.
func (p *Plugin) initClients(rpcURL string) error {
	p.httpClient = &http.Client{Timeout: 30 * time.Second}
	p.rpcURL = rpcURL
	return nil
}

func (p *Plugin) broadcastTransactionImpl(tx map[string]interface{}, signature string, rawTx string) (string, error) {
	httpClient := p.httpClient.(*http.Client)
	if rawTx != "" {
		return p.sendRawTransaction(httpClient, rawTx)
	}

	toStr := getString(tx, "to", "")
	valueStr := getString(tx, "value", "0x0")
	dataStr := getString(tx, "data", "0x")
	nonce := getUint64(tx, "nonce", 0)
	gasLimit := getUint64(tx, "gas_limit", 21000)
	gasPriceStr := getString(tx, "gas_price", "0x0")
	chainID := getUint64(tx, "chain_id", 1)

	gasPrice := new(big.Int)
	if _, ok := gasPrice.SetString(gasPriceStr, 0); !ok {
		return "", fmt.Errorf("invalid gas price: %s", gasPriceStr)
	}
	value := new(big.Int)
	if _, ok := value.SetString(valueStr, 0); !ok {
		return "", fmt.Errorf("invalid value: %s", valueStr)
	}

	toBytes, err := AddressToBytes(toStr)
	if err != nil {
		return "", fmt.Errorf("invalid to address: %w", err)
	}
	dataBytes, err := HexToBytes(dataStr)
	if err != nil {
		return "", fmt.Errorf("invalid data: %w", err)
	}

	sigHex := signature
	if len(sigHex) >= 2 && sigHex[:2] == "0x" {
		sigHex = sigHex[2:]
	}
	sigBytes, err := hex.DecodeString(sigHex)
	if err != nil {
		return "", fmt.Errorf("failed to decode signature: %w", err)
	}
	if len(sigBytes) < 64 {
		return "", fmt.Errorf("invalid signature length: expected 64 bytes, got %d", len(sigBytes))
	}
	r := new(big.Int).SetBytes(sigBytes[:32])
	s := new(big.Int).SetBytes(sigBytes[32:64])

	recoveryID := uint64(0)
	v := chainID*2 + 35 + recoveryID

	rawTxBytes, err := EncodeSignedTransaction(nonce, gasPrice, gasLimit, toBytes, value, dataBytes, chainID, v, r, s)
	if err != nil {
		return "", fmt.Errorf("failed to encode signed transaction: %w", err)
	}
	rawTxHex := fmt.Sprintf("0x%x", rawTxBytes)
	return p.sendRawTransaction(httpClient, rawTxHex)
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





