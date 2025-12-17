package ethereum

import (
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
)

func TestEthereumSign_LegacyAndEIP1559(t *testing.T) {
	// Create kernel with temp keystore and import a deterministic secp256k1 key.
	ks := t.TempDir()
	k, err := core.NewKernel(ks, "test", false)
	if err != nil {
		t.Fatalf("NewKernel: %v", err)
	}
	if err := k.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(func() { _ = k.Stop() })

	enclave := k.GetEnclave()
	priv := make([]byte, 32)
	for i := range priv {
		priv[i] = byte(i + 1)
	}
	_, err = enclave.ImportKeyPair("eth-key", priv, map[string]string{"chain": "ethereum"})
	if err != nil {
		t.Fatalf("ImportKeyPair: %v", err)
	}

	p := NewPlugin()
	p.SetKernel(k)
	if err := p.Initialize(map[string]interface{}{"rpc_url": "http://localhost"}); err != nil {
		t.Fatalf("Initialize: %v", err)
	}

	// Legacy tx
	legacy := map[string]any{
		"transaction": map[string]any{
			"nonce":     1,
			"gas_limit": 21000,
			"gas_price": "0x3b9aca00",
			"to":        "0x1111111111111111111111111111111111111111",
			"value":     "0x1",
			"data":      "0x",
			"chain_id":  1,
			"tx_type":   "legacy",
		},
		"key_id": "eth-key",
	}
	legacyParams, _ := json.Marshal(legacy)
	legacyResp, err := p.HandleMethod("ethereum.sign", legacyParams)
	if err != nil {
		t.Fatalf("ethereum.sign legacy: %v", err)
	}
	var legacyOut struct {
		Signature string `json:"signature"`
		RawTx     string `json:"raw_tx,omitempty"`
	}
	if err := json.Unmarshal(legacyResp, &legacyOut); err != nil {
		t.Fatalf("unmarshal legacy resp: %v", err)
	}
	if !strings.HasPrefix(legacyOut.Signature, "0x") {
		t.Fatalf("legacy signature should be 0x-prefixed")
	}
	sigBytes, _ := hex.DecodeString(strings.TrimPrefix(legacyOut.Signature, "0x"))
	if len(sigBytes) != 65 {
		t.Fatalf("legacy signature len=%d want 65", len(sigBytes))
	}
	if raw := legacyOut.RawTx; raw == "" || !strings.HasPrefix(raw, "0x") {
		t.Fatalf("legacy raw_tx should be present and 0x-prefixed")
	}

	// EIP-1559 tx
	eip1559 := map[string]any{
		"transaction": map[string]any{
			"nonce":                     1,
			"gas_limit":                 21000,
			"max_fee_per_gas":           "0x59682f00",
			"max_priority_fee_per_gas":  "0x3b9aca00",
			"to":                        "0x1111111111111111111111111111111111111111",
			"value":                     "0x1",
			"data":                      "0x",
			"chain_id":                  1,
			"tx_type":                   "eip1559",
		},
		"key_id": "eth-key",
	}
	eipParams, _ := json.Marshal(eip1559)
	eipResp, err := p.HandleMethod("ethereum.sign", eipParams)
	if err != nil {
		t.Fatalf("ethereum.sign eip1559: %v", err)
	}
	var eipOut struct {
		Signature string `json:"signature"`
		RawTx     string `json:"raw_tx,omitempty"`
	}
	if err := json.Unmarshal(eipResp, &eipOut); err != nil {
		t.Fatalf("unmarshal eip resp: %v", err)
	}
	if raw := eipOut.RawTx; raw == "" || !strings.HasPrefix(raw, "0x02") {
		t.Fatalf("eip1559 raw_tx should start with 0x02, got %q", raw[:min(4, len(raw))])
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}


