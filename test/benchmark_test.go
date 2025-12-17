package test

import (
	"encoding/json"
	"testing"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
	og "github.com/mystery-singer/sui-walrus-seal-0g-signer/plugins/0g"
	"github.com/mystery-singer/sui-walrus-seal-0g-signer/plugins/seal"
	"github.com/mystery-singer/sui-walrus-seal-0g-signer/plugins/sui"
	"github.com/mystery-singer/sui-walrus-seal-0g-signer/plugins/walrus"
)

func BenchmarkSuiSign(b *testing.B) {
	kernel, _ := core.NewKernel("/tmp/test-keystore", "test-password", false)
	kernel.RegisterPlugin(sui.NewPlugin())
	kernel.Start()
	defer kernel.Stop()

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

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		kernel.HandleJSONRPC(&req)
	}
}

func Benchmark0GSign(b *testing.B) {
	kernel, _ := core.NewKernel("/tmp/test-keystore", "test-password", false)
	kernel.RegisterPlugin(og.NewPlugin())
	kernel.Start()
	defer kernel.Stop()

	req := core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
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

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		kernel.HandleJSONRPC(&req)
	}
}

func BenchmarkWalrusStore(b *testing.B) {
	kernel, _ := core.NewKernel("/tmp/test-keystore", "test-password", false)
	kernel.RegisterPlugin(walrus.NewPlugin())
	kernel.Start()
	defer kernel.Stop()

	req := core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "walrus.store",
		Params: json.RawMessage(`{
			"data": "SGVsbG8gV29ybGQ=",
			"content_type": "text/plain",
			"key_id": "key-1"
		}`),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		kernel.HandleJSONRPC(&req)
	}
}

func BenchmarkSealAttest(b *testing.B) {
	kernel, _ := core.NewKernel("/tmp/test-keystore", "test-password", false)
	kernel.RegisterPlugin(seal.NewPlugin())
	kernel.Start()
	defer kernel.Stop()

	req := core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "seal.attest",
		Params: json.RawMessage(`{
			"data": "SGVsbG8gV29ybGQ=",
			"metadata": {
				"source": "walrus"
			},
			"key_id": "key-1"
		}`),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		kernel.HandleJSONRPC(&req)
	}
}
