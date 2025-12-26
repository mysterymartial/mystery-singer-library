package solana

import (
	"encoding/base64"
	"encoding/json"
	"testing"
)

func TestParseAndReplaceSignature(t *testing.T) {
	msg := []byte("hello-solana-message")
	placeholder := make([]byte, 64)
	tx, err := BuildSignedTransactionSingleSig(msg, placeholder)
	if err != nil {
		t.Fatalf("BuildSignedTransactionSingleSig: %v", err)
	}

	n, sigs, parsedMsg, err := ParseTransaction(tx)
	if err != nil {
		t.Fatalf("ParseTransaction: %v", err)
	}
	if n != 1 {
		t.Fatalf("expected sigCount=1, got %d", n)
	}
	if len(sigs) != 1 || len(sigs[0]) != 64 {
		t.Fatalf("expected 1 signature of len 64, got %d", len(sigs))
	}
	if string(parsedMsg) != string(msg) {
		t.Fatalf("message mismatch: got %q want %q", string(parsedMsg), string(msg))
	}

	newSig := make([]byte, 64)
	for i := range newSig {
		newSig[i] = byte(i + 1)
	}
	tx2, err := ReplaceSignature(tx, 0, newSig)
	if err != nil {
		t.Fatalf("ReplaceSignature: %v", err)
	}
	_, sigs2, _, err := ParseTransaction(tx2)
	if err != nil {
		t.Fatalf("ParseTransaction(2): %v", err)
	}
	if string(sigs2[0]) != string(newSig) {
		t.Fatalf("signature not replaced")
	}
}

func TestHandleSignValidation_NoKernel(t *testing.T) {
	p := NewPlugin()
	// Provide minimal init (no kernel set)
	_ = p.Initialize(map[string]interface{}{"rpc_url": "http://localhost"})

	// Build a dummy tx
	msg := []byte("m")
	tx, _ := BuildSignedTransactionSingleSig(msg, make([]byte, 64))
	params := map[string]any{
		"transaction_base64": base64.StdEncoding.EncodeToString(tx),
		"key_id":             "key-1",
		"signer_index":       0,
	}
	b, _ := json.Marshal(params)
	_, err := p.HandleMethod("solana.sign", b)
	if err == nil {
		t.Fatalf("expected error without kernel")
	}
}





