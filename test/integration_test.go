package test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
	og "github.com/mystery-singer/sui-walrus-seal-0g-signer/plugins/0g"
	"github.com/mystery-singer/sui-walrus-seal-0g-signer/plugins/seal"
	"github.com/mystery-singer/sui-walrus-seal-0g-signer/plugins/sui"
	"github.com/mystery-singer/sui-walrus-seal-0g-signer/plugins/walrus"
)

func TestIntegration(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION_TESTS") != "true" {
		t.Skip("Skipping integration test (set RUN_INTEGRATION_TESTS=true to run)")
	}
	// Create kernel
	kernel, err := core.NewKernel("/tmp/test-keystore", "test-password", false)
	if err != nil {
		t.Fatalf("Failed to create kernel: %v", err)
	}

	// Register plugins
	if err := kernel.RegisterPlugin(sui.NewPlugin()); err != nil {
		t.Fatalf("Failed to register Sui plugin: %v", err)
	}

	if err := kernel.RegisterPlugin(walrus.NewPlugin()); err != nil {
		t.Fatalf("Failed to register Walrus plugin: %v", err)
	}

	if err := kernel.RegisterPlugin(seal.NewPlugin()); err != nil {
		t.Fatalf("Failed to register Seal plugin: %v", err)
	}

	if err := kernel.RegisterPlugin(og.NewPlugin()); err != nil {
		t.Fatalf("Failed to register 0G plugin: %v", err)
	}

	// Start kernel
	if err := kernel.Start(); err != nil {
		t.Fatalf("Failed to start kernel: %v", err)
	}
	defer kernel.Stop()

	// Test Sui signing
	testSuiSign(t, kernel)

	// Test Walrus storage
	testWalrusStore(t, kernel)

	// Test Seal attestation
	testSealAttest(t, kernel)

	// Test 0G signing
	test0GSign(t, kernel)

	// Test 0G storage
	test0GStore(t, kernel)
}

func testSuiSign(t *testing.T, kernel *core.Kernel) {
	req := core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "sui.sign",
		Params: json.RawMessage(`{
			"transaction": {
				"kind": "transfer",
				"sender": "0x123",
				"recipient": "0x456",
				"amount": "1000000000"
			},
			"key_id": "key-1"
		}`),
	}

	resp, err := kernel.HandleJSONRPC(&req)
	if err != nil {
		t.Errorf("Failed to handle Sui sign request: %v", err)
		return
	}

	if resp.Error != nil {
		t.Errorf("Sui sign error: %v", resp.Error)
	}
}

func testWalrusStore(t *testing.T, kernel *core.Kernel) {
	req := core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      2,
		Method:  "walrus.store",
		Params: json.RawMessage(`{
			"data": "SGVsbG8gV29ybGQ=",
			"content_type": "text/plain",
			"key_id": "key-1"
		}`),
	}

	resp, err := kernel.HandleJSONRPC(&req)
	if err != nil {
		t.Errorf("Failed to handle Walrus store request: %v", err)
		return
	}

	if resp.Error != nil {
		t.Errorf("Walrus store error: %v", resp.Error)
	}
}

func testSealAttest(t *testing.T, kernel *core.Kernel) {
	req := core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      3,
		Method:  "seal.attest",
		Params: json.RawMessage(`{
			"data": "SGVsbG8gV29ybGQ=",
			"metadata": {
				"source": "walrus"
			},
			"key_id": "key-1"
		}`),
	}

	resp, err := kernel.HandleJSONRPC(&req)
	if err != nil {
		t.Errorf("Failed to handle Seal attest request: %v", err)
		return
	}

	if resp.Error != nil {
		t.Errorf("Seal attest error: %v", resp.Error)
	}
}

func test0GSign(t *testing.T, kernel *core.Kernel) {
	req := core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      4,
		Method:  "0g.sign",
		Params: json.RawMessage(`{
			"transaction": {
				"to": "0x123",
				"value": "1000000000000000000",
				"data": "0x",
				"nonce": 1,
				"gas_limit": 21000,
				"gas_price": "20000000000"
			},
			"key_id": "key-1"
		}`),
	}

	resp, err := kernel.HandleJSONRPC(&req)
	if err != nil {
		t.Errorf("Failed to handle 0G sign request: %v", err)
		return
	}

	if resp.Error != nil {
		t.Errorf("0G sign error: %v", resp.Error)
	}
}

func test0GStore(t *testing.T, kernel *core.Kernel) {
	req := core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      5,
		Method:  "0g.store",
		Params: json.RawMessage(`{
			"blob": "SGVsbG8gV29ybGQ=",
			"ai_metadata": {
				"model": "gpt-4",
				"prompt": "Generate image",
				"version": "1.0"
			},
			"key_id": "key-1"
		}`),
	}

	resp, err := kernel.HandleJSONRPC(&req)
	if err != nil {
		t.Errorf("Failed to handle 0G store request: %v", err)
		return
	}

	if resp.Error != nil {
		t.Errorf("0G store error: %v", resp.Error)
	}
}
