package solana

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"github.com/mr-tron/base58"
	"github.com/mystery-singer/sui-walrus-seal-0g-signer/comm"
	cfg "github.com/mystery-singer/sui-walrus-seal-0g-signer/config"
	"github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
)

// Plugin implements the Solana plugin
type Plugin struct {
	config     map[string]interface{}
	kernel     *core.Kernel
	rpcURL     string
	jrpcClient *comm.JRPCClient
}

// NewPlugin creates a new Solana plugin
func NewPlugin() *Plugin {
	return &Plugin{config: make(map[string]interface{})}
}

func (p *Plugin) Name() string    { return "solana" }
func (p *Plugin) Version() string { return "1.0.0" }

// Initialize initializes the plugin
func (p *Plugin) Initialize(cfgMap map[string]interface{}) error {
	p.config = cfgMap
	p.rpcURL = getString(cfgMap, "rpc_url", cfg.GetRPCURL("solana", "https://api.mainnet-beta.solana.com", "https://api.testnet.solana.com"))
	return p.initClient(p.rpcURL)
}

// SetKernel sets the kernel reference
func (p *Plugin) SetKernel(kernel *core.Kernel) { p.kernel = kernel }
func (p *Plugin) Shutdown() error               { return nil }

// HandleMethod handles JSON-RPC methods
func (p *Plugin) HandleMethod(method string, params json.RawMessage) (json.RawMessage, error) {
	switch method {
	case "solana.sign":
		return p.handleSign(params)
	case "solana.broadcast":
		return p.handleBroadcast(params)
	case "solana.getBalance":
		return p.handleGetBalance(params)
	case "solana.getTransaction":
		return p.handleGetTransaction(params)
	case "solana.getLatestBlockhash":
		return p.handleGetLatestBlockhash(params)
	default:
		return nil, fmt.Errorf("unknown method: %s", method)
	}
}

// handleSign expects an unsigned Solana transaction (base64) and returns signature + signed transaction (base64).
//
// Params:
// {
//   "transaction_base64": "...", // Solana Transaction bytes with placeholder signatures
//   "key_id": "key-1"
//   "signer_index": 0
// }
func (p *Plugin) handleSign(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		TransactionBase64 string `json:"transaction_base64"`
		KeyID              string `json:"key_id"`
		SignerIndex        *int   `json:"signer_index,omitempty"`
	}
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}
	if req.TransactionBase64 == "" || req.KeyID == "" {
		return nil, fmt.Errorf("transaction_base64 and key_id are required")
	}

	if p.kernel == nil {
		return nil, fmt.Errorf("kernel not set")
	}

	txBytes, err := base64.StdEncoding.DecodeString(req.TransactionBase64)
	if err != nil {
		return nil, fmt.Errorf("invalid transaction_base64: %w", err)
	}

	signerIndex := 0
	if req.SignerIndex != nil {
		signerIndex = *req.SignerIndex
	}

	// Parse tx => message is what gets signed
	_, _, msg, err := ParseTransaction(txBytes)
	if err != nil {
		return nil, fmt.Errorf("invalid solana transaction: %w", err)
	}

	sig, err := signWithKey(msg, req.KeyID, p.kernel)
	if err != nil {
		return nil, fmt.Errorf("failed to sign: %w", err)
	}
	if len(sig) != 64 {
		return nil, fmt.Errorf("invalid signature length: expected 64 bytes, got %d", len(sig))
	}

	signedTx, err := ReplaceSignature(txBytes, signerIndex, sig)
	if err != nil {
		return nil, fmt.Errorf("failed to build signed transaction: %w", err)
	}

	result := map[string]interface{}{
		"signature_base64":    base64.StdEncoding.EncodeToString(sig),
		"signature_base58":    base58.Encode(sig),
		"transaction_base64":  base64.StdEncoding.EncodeToString(signedTx),
		"signed_at_unix":      time.Now().Unix(),
		"message_bytes_len":   len(msg),
		"signature_bytes_len": len(sig),
		"signer_index":        signerIndex,
	}
	return json.Marshal(result)
}

// handleBroadcast broadcasts a signed Solana transaction (base64) using sendTransaction.
//
// Params:
// { "transaction_base64": "...", "skip_preflight": false, "preflight_commitment": "processed" }
func (p *Plugin) handleBroadcast(params json.RawMessage) (json.RawMessage, error) {
	if p.jrpcClient == nil {
		return nil, fmt.Errorf("rpc client not available on this build target")
	}
	var req struct {
		TransactionBase64    string `json:"transaction_base64"`
		SkipPreflight        bool   `json:"skip_preflight,omitempty"`
		PreflightCommitment  string `json:"preflight_commitment,omitempty"` // processed/confirmed/finalized
		MaxRetries           *int   `json:"max_retries,omitempty"`
		MinContextSlot       *int   `json:"min_context_slot,omitempty"`
	}
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}
	if req.TransactionBase64 == "" {
		return nil, fmt.Errorf("transaction_base64 is required")
	}

	// Validate base64
	if _, err := base64.StdEncoding.DecodeString(req.TransactionBase64); err != nil {
		return nil, fmt.Errorf("invalid transaction_base64: %w", err)
	}

	opts := map[string]interface{}{
		"encoding":      "base64",
		"skipPreflight": req.SkipPreflight,
	}
	if req.PreflightCommitment != "" {
		opts["preflightCommitment"] = req.PreflightCommitment
	}
	if req.MaxRetries != nil {
		opts["maxRetries"] = *req.MaxRetries
	}
	if req.MinContextSlot != nil {
		opts["minContextSlot"] = *req.MinContextSlot
	}

	rpcParams := []interface{}{req.TransactionBase64, opts}
	raw, err := p.jrpcClient.Call("sendTransaction", rpcParams)
	if err != nil {
		return nil, fmt.Errorf("sendTransaction failed: %w", err)
	}

	// Usually returns the transaction signature (base58) as string.
	var sig string
	_ = json.Unmarshal(raw, &sig)

	return json.Marshal(map[string]interface{}{
		"signature": sig,
		"result":    json.RawMessage(raw),
	})
}

// handleGetBalance:
// Params: { "address": "..." , "commitment": "processed" }
func (p *Plugin) handleGetBalance(params json.RawMessage) (json.RawMessage, error) {
	if p.jrpcClient == nil {
		return nil, fmt.Errorf("rpc client not available on this build target")
	}
	var req struct {
		Address    string `json:"address"`
		Commitment string `json:"commitment,omitempty"`
	}
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}
	if req.Address == "" {
		return nil, fmt.Errorf("address is required")
	}

	opts := map[string]interface{}{}
	if req.Commitment != "" {
		opts["commitment"] = req.Commitment
	}
	rpcParams := []interface{}{req.Address}
	if len(opts) > 0 {
		rpcParams = append(rpcParams, opts)
	}

	raw, err := p.jrpcClient.Call("getBalance", rpcParams)
	if err != nil {
		return nil, fmt.Errorf("getBalance failed: %w", err)
	}
	return raw, nil
}

// handleGetTransaction:
// Params: { "signature": "...", "encoding": "jsonParsed", "commitment": "confirmed" }
func (p *Plugin) handleGetTransaction(params json.RawMessage) (json.RawMessage, error) {
	if p.jrpcClient == nil {
		return nil, fmt.Errorf("rpc client not available on this build target")
	}
	var req struct {
		Signature  string `json:"signature"`
		Encoding   string `json:"encoding,omitempty"`
		Commitment string `json:"commitment,omitempty"`
	}
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}
	if req.Signature == "" {
		return nil, fmt.Errorf("signature is required")
	}
	opts := map[string]interface{}{}
	if req.Encoding != "" {
		opts["encoding"] = req.Encoding
	} else {
		opts["encoding"] = "jsonParsed"
	}
	if req.Commitment != "" {
		opts["commitment"] = req.Commitment
	}
	rpcParams := []interface{}{req.Signature, opts}
	raw, err := p.jrpcClient.Call("getTransaction", rpcParams)
	if err != nil {
		return nil, fmt.Errorf("getTransaction failed: %w", err)
	}
	return raw, nil
}

// handleGetLatestBlockhash:
// Params: { "commitment": "processed" }
func (p *Plugin) handleGetLatestBlockhash(params json.RawMessage) (json.RawMessage, error) {
	if p.jrpcClient == nil {
		return nil, fmt.Errorf("rpc client not available on this build target")
	}
	var req struct {
		Commitment string `json:"commitment,omitempty"`
	}
	_ = json.Unmarshal(params, &req)

	opts := map[string]interface{}{}
	if req.Commitment != "" {
		opts["commitment"] = req.Commitment
	}
	rpcParams := []interface{}{}
	if len(opts) > 0 {
		rpcParams = append(rpcParams, opts)
	}
	raw, err := p.jrpcClient.Call("getLatestBlockhash", rpcParams)
	if err != nil {
		return nil, fmt.Errorf("getLatestBlockhash failed: %w", err)
	}
	return raw, nil
}

func getString(m map[string]interface{}, key, defaultValue string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return defaultValue
}

func signWithKey(data []byte, keyID string, kernel *core.Kernel) ([]byte, error) {
	enclave := kernel.GetEnclave()
	sig, err := enclave.Sign(keyID, data)
	if err != nil {
		return nil, fmt.Errorf("failed to sign: %w", err)
	}
	return sig, nil
}


