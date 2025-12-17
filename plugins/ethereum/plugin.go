package ethereum

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"time"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
	"golang.org/x/crypto/sha3"
)

// Plugin implements the Ethereum plugin (EVM JSON-RPC)
type Plugin struct {
	config      map[string]interface{}
	kernel      *core.Kernel
	chainClient interface{} // reserved (mirrors xdc structure)
	httpClient  interface{} // *http.Client
	rpcURL      string
}

func NewPlugin() *Plugin { return &Plugin{config: make(map[string]interface{})} }
func (p *Plugin) Name() string { return "ethereum" }
func (p *Plugin) Version() string { return "1.0.0" }

func (p *Plugin) Initialize(config map[string]interface{}) error {
	p.config = config
	rpcURL := getString(config, "rpc_url", "https://cloudflare-eth.com")
	p.rpcURL = rpcURL
	return p.initClients(rpcURL)
}

func (p *Plugin) SetKernel(kernel *core.Kernel) { p.kernel = kernel }
func (p *Plugin) Shutdown() error { return nil }

func (p *Plugin) HandleMethod(method string, params json.RawMessage) (json.RawMessage, error) {
	switch method {
	case "ethereum.sign":
		return p.handleSign(params)
	case "ethereum.broadcast":
		return p.handleBroadcast(params)
	case "ethereum.getBalance":
		return p.handleGetBalance(params)
	case "ethereum.getTransactionCount":
		return p.handleGetTransactionCount(params)
	case "ethereum.getTransactionReceipt":
		return p.handleGetTransactionReceipt(params)
	default:
		return nil, fmt.Errorf("unknown method: %s", method)
	}
}

func (p *Plugin) handleSign(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		Transaction map[string]interface{} `json:"transaction"`
		KeyID       string                 `json:"key_id"`
	}
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	tx, err := p.buildTransaction(req.Transaction)
	if err != nil {
		return nil, fmt.Errorf("failed to build transaction: %w", err)
	}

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
		RawTx:       getString(signedTx.Transaction.Data, "raw_tx", ""),
	}
	return json.Marshal(result)
}

func (p *Plugin) handleBroadcast(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		Signature   string                 `json:"signature"`
		Transaction map[string]interface{} `json:"transaction"`
		RawTx       string                 `json:"raw_tx,omitempty"`
	}
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	txHash, err := p.broadcastTransaction(req.Transaction, req.Signature, req.RawTx)
	if err != nil {
		return nil, fmt.Errorf("failed to broadcast transaction: %w", err)
	}
	return json.Marshal(map[string]interface{}{"tx_hash": txHash})
}

func (p *Plugin) handleGetBalance(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		Address string `json:"address"`
		Block   string `json:"block,omitempty"`
	}
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}
	if req.Block == "" {
		req.Block = "latest"
	}
	bal, err := p.getBalance(req.Address, req.Block)
	if err != nil {
		return nil, fmt.Errorf("failed to get balance: %w", err)
	}
	return json.Marshal(map[string]interface{}{
		"address": req.Address,
		"balance": bal,
		"block":   req.Block,
	})
}

func (p *Plugin) handleGetTransactionCount(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		Address string `json:"address"`
		Block   string `json:"block,omitempty"`
	}
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}
	if req.Block == "" {
		req.Block = "latest"
	}
	nonce, err := p.getTransactionCount(req.Address, req.Block)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction count: %w", err)
	}
	return json.Marshal(map[string]interface{}{
		"address": req.Address,
		"nonce":   nonce,
		"block":   req.Block,
	})
}

func (p *Plugin) handleGetTransactionReceipt(params json.RawMessage) (json.RawMessage, error) {
	var req struct {
		TxHash string `json:"tx_hash"`
	}
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}
	receipt, err := p.getTransactionReceipt(req.TxHash)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction receipt: %w", err)
	}
	return json.Marshal(receipt)
}

func (p *Plugin) buildTransaction(data map[string]interface{}) (*core.Transaction, error) {
	tx := &core.Transaction{
		ID:        generateID(),
		Chain:     "ethereum",
		Type:      getString(data, "type", "transfer"),
		Data:      data,
		Timestamp: time.Now(),
	}
	return tx, nil
}

// signTransaction signs an Ethereum transaction using secp256k1 + Keccak256 (production-correct).
// Supports:
// - legacy (EIP-155): tx_type="legacy" (default)
// - EIP-1559 (type 0x02): tx_type="eip1559"
func (p *Plugin) signTransaction(tx *core.Transaction, keyID string) (*core.SignedTransaction, error) {
	if p.kernel == nil {
		return nil, fmt.Errorf("kernel not set")
	}
	enclave := p.kernel.GetEnclave()
	if enclave == nil {
		return nil, fmt.Errorf("enclave not initialized")
	}
	keyPair, err := enclave.GetKeyPair(keyID)
	if err != nil {
		return nil, fmt.Errorf("failed to get key pair: %w", err)
	}

	nonce := getUint64(tx.Data, "nonce", 0)
	gasLimit := getUint64(tx.Data, "gas_limit", 21000)
	toStr := getString(tx.Data, "to", "")
	valueStr := getString(tx.Data, "value", "0x0")
	dataStr := getString(tx.Data, "data", "0x")
	chainID := getUint64(tx.Data, "chain_id", 1) // Ethereum mainnet
	txType := getString(tx.Data, "tx_type", "legacy")

	value := new(big.Int)
	if _, ok := value.SetString(valueStr, 0); !ok {
		return nil, fmt.Errorf("invalid value: %s", valueStr)
	}

	toBytes, err := AddressToBytes(toStr)
	if err != nil {
		return nil, fmt.Errorf("invalid to address: %w", err)
	}
	dataBytes, err := HexToBytes(dataStr)
	if err != nil {
		return nil, fmt.Errorf("invalid data: %w", err)
	}

	var unsigned []byte
	switch txType {
	case "legacy":
		gasPriceStr := getString(tx.Data, "gas_price", "0x0")
		gasPrice := new(big.Int)
		if _, ok := gasPrice.SetString(gasPriceStr, 0); !ok {
			return nil, fmt.Errorf("invalid gas price: %s", gasPriceStr)
		}
		var err error
		unsigned, err = EncodeTransaction(nonce, gasPrice, gasLimit, toBytes, value, dataBytes, chainID)
		if err != nil {
			return nil, fmt.Errorf("failed to encode legacy tx: %w", err)
		}
	case "eip1559":
		maxFeeStr := getString(tx.Data, "max_fee_per_gas", "")
		maxPrioStr := getString(tx.Data, "max_priority_fee_per_gas", "")
		if maxFeeStr == "" || maxPrioStr == "" {
			return nil, fmt.Errorf("max_fee_per_gas and max_priority_fee_per_gas are required for eip1559")
		}
		maxFee := new(big.Int)
		if _, ok := maxFee.SetString(maxFeeStr, 0); !ok {
			return nil, fmt.Errorf("invalid max_fee_per_gas: %s", maxFeeStr)
		}
		maxPrio := new(big.Int)
		if _, ok := maxPrio.SetString(maxPrioStr, 0); !ok {
			return nil, fmt.Errorf("invalid max_priority_fee_per_gas: %s", maxPrioStr)
		}
		var err error
		unsigned, err = EncodeEIP1559Unsigned(chainID, nonce, maxPrio, maxFee, gasLimit, toBytes, value, dataBytes)
		if err != nil {
			return nil, fmt.Errorf("failed to encode eip1559 tx: %w", err)
		}
	default:
		return nil, fmt.Errorf("unsupported tx_type: %s", txType)
	}

	digest := keccak256(unsigned)
	sig, err := enclave.Sign(keyID, digest)
	if err != nil {
		return nil, fmt.Errorf("failed to sign: %w", err)
	}
	if len(sig) != 65 {
		return nil, fmt.Errorf("invalid secp256k1 signature length: expected 65, got %d", len(sig))
	}
	recID := uint64(sig[0])
	r := new(big.Int).SetBytes(sig[1:33])
	s := new(big.Int).SetBytes(sig[33:65])

	rawTxHex := ""
	switch txType {
	case "legacy":
		gasPriceStr := getString(tx.Data, "gas_price", "0x0")
		gasPrice := new(big.Int)
		if _, ok := gasPrice.SetString(gasPriceStr, 0); !ok {
			return nil, fmt.Errorf("invalid gas price: %s", gasPriceStr)
		}
		v := chainID*2 + 35 + recID
		signedRaw, err := EncodeSignedTransaction(nonce, gasPrice, gasLimit, toBytes, value, dataBytes, chainID, v, r, s)
		if err != nil {
			return nil, fmt.Errorf("failed to encode signed legacy tx: %w", err)
		}
		rawTxHex = fmt.Sprintf("0x%x", signedRaw)
	case "eip1559":
		signedRaw, err := EncodeEIP1559Signed(chainID, nonce, tx.Data, gasLimit, toBytes, value, dataBytes, recID, r, s)
		if err != nil {
			return nil, fmt.Errorf("failed to encode signed eip1559 tx: %w", err)
		}
		rawTxHex = fmt.Sprintf("0x%x", signedRaw)
	}

	signedTx := &core.SignedTransaction{
		Transaction: *tx,
		Signature:   fmt.Sprintf("0x%x", sig),
		PublicKey:   fmt.Sprintf("0x%x", keyPair.PublicKey),
		Timestamp:   time.Now(),
	}
	signedTx.Transaction.Data["raw_tx"] = rawTxHex
	return signedTx, nil
}

func (p *Plugin) broadcastTransaction(tx map[string]interface{}, signature string, rawTx string) (string, error) {
	return p.broadcastTransactionImpl(tx, signature, rawTx)
}

func (p *Plugin) getBalance(address string, block string) (string, error) {
	return p.getBalanceImpl(address, block)
}

func (p *Plugin) getTransactionCount(address string, block string) (uint64, error) {
	return p.getTransactionCountImpl(address, block)
}

func (p *Plugin) getTransactionReceipt(txHash string) (map[string]interface{}, error) {
	return p.getTransactionReceiptImpl(txHash)
}

// helpers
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

func signWithKey(data []byte, keyID string, kernel *core.Kernel) ([]byte, error) {
	enclave := kernel.GetEnclave()
	signature, err := enclave.Sign(keyID, data)
	if err != nil {
		return nil, fmt.Errorf("failed to sign: %w", err)
	}
	return signature, nil
}

func keccak256(b []byte) []byte {
	h := sha3.NewLegacyKeccak256()
	_, _ = h.Write(b)
	return h.Sum(nil)
}


