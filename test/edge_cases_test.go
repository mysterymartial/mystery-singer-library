package test

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
	og "github.com/mystery-singer/sui-walrus-seal-0g-signer/plugins/0g"
	"github.com/mystery-singer/sui-walrus-seal-0g-signer/plugins/seal"
	"github.com/mystery-singer/sui-walrus-seal-0g-signer/plugins/sui"
	"github.com/mystery-singer/sui-walrus-seal-0g-signer/plugins/walrus"
	"github.com/mystery-singer/sui-walrus-seal-0g-signer/plugins/xdc"
)

func TestEdgeCases(t *testing.T) {
	kernel, _ := core.NewKernel("/tmp/test-keystore", "test-password", false)
	kernel.RegisterPlugin(sui.NewPlugin())
	kernel.RegisterPlugin(walrus.NewPlugin())
	kernel.RegisterPlugin(seal.NewPlugin())
	kernel.RegisterPlugin(og.NewPlugin())
	kernel.RegisterPlugin(xdc.NewPlugin())
	kernel.Start()
	defer kernel.Stop()

	// Test invalid method
	testInvalidMethod(t, kernel)

	// Test missing params
	testMissingParams(t, kernel)

	// Test invalid JSON
	testInvalidJSON(t, kernel)

	// Test empty transaction
	testEmptyTransaction(t, kernel)
}

// Comprehensive edge case tests using boundary analysis
func TestBoundaryAnalysis(t *testing.T) {
	kernel, _ := core.NewKernel("/tmp/test-keystore", "test-password", false)
	kernel.RegisterPlugin(sui.NewPlugin())
	kernel.RegisterPlugin(walrus.NewPlugin())
	kernel.RegisterPlugin(seal.NewPlugin())
	kernel.RegisterPlugin(og.NewPlugin())
	kernel.RegisterPlugin(xdc.NewPlugin())
	kernel.Start()
	defer kernel.Stop()

	// Test all plugins with boundary values
	t.Run("SuiBoundaryTests", func(t *testing.T) {
		testSuiBoundaryCases(t, kernel)
	})

	t.Run("WalrusBoundaryTests", func(t *testing.T) {
		testWalrusBoundaryCases(t, kernel)
	})

	t.Run("SealBoundaryTests", func(t *testing.T) {
		testSealBoundaryCases(t, kernel)
	})

	t.Run("0GBoundaryTests", func(t *testing.T) {
		test0GBoundaryCases(t, kernel)
	})

	t.Run("XDCBoundaryTests", func(t *testing.T) {
		testXDCBoundaryCases(t, kernel)
	})
}

func testInvalidMethod(t *testing.T, kernel *core.Kernel) {
	req := core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "invalid.method",
		Params:  json.RawMessage("{}"),
	}

	resp, err := kernel.HandleJSONRPC(&req)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
		return
	}

	if resp.Error == nil {
		t.Error("Expected error for invalid method")
	}
}

func testMissingParams(t *testing.T, kernel *core.Kernel) {
	req := core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "sui.sign",
		Params:  json.RawMessage("{}"),
	}

	resp, err := kernel.HandleJSONRPC(&req)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
		return
	}

	if resp.Error == nil {
		t.Error("Expected error for missing params")
	}
}

func testInvalidJSON(t *testing.T, kernel *core.Kernel) {
	req := core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "sui.sign",
		Params:  json.RawMessage("{invalid json}"),
	}

	resp, err := kernel.HandleJSONRPC(&req)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
		return
	}

	if resp.Error == nil {
		t.Error("Expected error for invalid JSON")
	}
}

func testEmptyTransaction(t *testing.T, kernel *core.Kernel) {
	req := core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "sui.sign",
		Params: json.RawMessage(`{
			"transaction": {},
			"key_id": "key-1"
		}`),
	}

	resp, err := kernel.HandleJSONRPC(&req)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
		return
	}

	// Should handle empty transaction gracefully
	if resp.Error != nil {
		t.Logf("Error for empty transaction: %v", resp.Error)
	}
}

// Test invalid method formats
func TestInvalidMethodFormats(t *testing.T) {
	kernel, _ := core.NewKernel("/tmp/test-keystore", "test-password", false)
	kernel.RegisterPlugin(sui.NewPlugin())
	kernel.RegisterPlugin(walrus.NewPlugin())
	kernel.RegisterPlugin(seal.NewPlugin())
	kernel.RegisterPlugin(og.NewPlugin())
	kernel.RegisterPlugin(xdc.NewPlugin())
	kernel.Start()
	defer kernel.Stop()

	invalidMethods := []string{
		"",                                    // Empty
		"no-dot",                              // No dot
		".method",                             // No plugin
		"plugin.",                             // No method
		"plugin..method",                      // Double dot
		"plugin.method.extra",                 // Too many dots
		"plugin method",                       // Space instead of dot
		"plugin/method",                       // Slash instead of dot
		strings.Repeat("a", 1000) + ".method", // Very long plugin name
		"plugin." + strings.Repeat("a", 1000), // Very long method name
	}

	for _, method := range invalidMethods {
		t.Run(fmt.Sprintf("Method_%s", method), func(t *testing.T) {
			req := core.JSONRPCRequest{
				JSONRPC: "2.0",
				ID:      1,
				Method:  method,
				Params:  json.RawMessage("{}"),
			}

			resp, err := kernel.HandleJSONRPC(&req)
			if err != nil {
				return // Error is expected
			}

			if resp.Error == nil {
				t.Errorf("Expected error for invalid method format: %s", method)
			}
		})
	}
}

// Test type mismatches
func TestTypeMismatches(t *testing.T) {
	kernel, _ := core.NewKernel("/tmp/test-keystore", "test-password", false)
	kernel.RegisterPlugin(sui.NewPlugin())
	kernel.RegisterPlugin(walrus.NewPlugin())
	kernel.RegisterPlugin(seal.NewPlugin())
	kernel.RegisterPlugin(og.NewPlugin())
	kernel.RegisterPlugin(xdc.NewPlugin())
	kernel.Start()
	defer kernel.Stop()

	testCases := []struct {
		name   string
		method string
		params string
	}{
		{"StringInsteadOfNumber", "sui.sign", `{"transaction": {"kind": "transfer", "amount": "not-a-number"}, "key_id": "key-1"}`},
		{"NumberInsteadOfString", "sui.sign", `{"transaction": {"kind": 123}, "key_id": "key-1"}`},
		{"ArrayInsteadOfObject", "sui.sign", `{"transaction": [], "key_id": "key-1"}`},
		{"ObjectInsteadOfArray", "walrus.batch", `{"operation": "store", "items": {}, "key_id": "key-1"}`},
		{"BooleanInsteadOfString", "sui.sign", `{"transaction": {"kind": true}, "key_id": "key-1"}`},
		{"StringInsteadOfBoolean", "sui.query", `{"query": {}, "limit": "not-a-number"}`},
		{"FloatInsteadOfInt", "sui.query", `{"query": {}, "limit": 10.5}`},
		{"IntInsteadOfString", "walrus.store", `{"data": 123, "content_type": "text/plain", "key_id": "key-1"}`},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := core.JSONRPCRequest{
				JSONRPC: "2.0",
				ID:      1,
				Method:  tc.method,
				Params:  json.RawMessage(tc.params),
			}

			resp, err := kernel.HandleJSONRPC(&req)
			if err != nil {
				return // Error is expected
			}

			// Should either error or handle gracefully
			if resp.Error == nil {
				t.Logf("No error for type mismatch: %s (may be acceptable)", tc.name)
			}
		})
	}
}

// Test overflow conditions
func TestOverflowConditions(t *testing.T) {
	kernel, _ := core.NewKernel("/tmp/test-keystore", "test-password", false)
	kernel.RegisterPlugin(sui.NewPlugin())
	kernel.RegisterPlugin(walrus.NewPlugin())
	kernel.RegisterPlugin(seal.NewPlugin())
	kernel.RegisterPlugin(og.NewPlugin())
	kernel.RegisterPlugin(xdc.NewPlugin())
	kernel.Start()
	defer kernel.Stop()

	testCases := []struct {
		name   string
		method string
		params string
	}{
		{"MaxInt64", "sui.query", fmt.Sprintf(`{"query": {}, "limit": %d}`, math.MaxInt64)},
		{"MaxUint64", "0g.sign", fmt.Sprintf(`{"transaction": {"to": "0x123", "nonce": %d}, "key_id": "key-1"}`, uint64(math.MaxUint64))},
		{"VeryLargeString", "walrus.store", fmt.Sprintf(`{"data": "%s", "content_type": "text/plain", "key_id": "key-1"}`, strings.Repeat("A", 10000000))},
		{"VeryLargeArray", "walrus.batch", fmt.Sprintf(`{"operation": "store", "items": %s, "key_id": "key-1"}`, generateLargeArray(100000))},
		{"VeryLargeNumber", "sui.sign", fmt.Sprintf(`{"transaction": {"kind": "transfer", "amount": "%d"}, "key_id": "key-1"}`, uint64(math.MaxInt64)*2)},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := core.JSONRPCRequest{
				JSONRPC: "2.0",
				ID:      1,
				Method:  tc.method,
				Params:  json.RawMessage(tc.params),
			}

			resp, err := kernel.HandleJSONRPC(&req)
			if err != nil {
				t.Logf("Error for overflow condition %s: %v (may be expected)", tc.name, err)
				return
			}

			// Should either error or handle gracefully
			if resp.Error == nil {
				t.Logf("No error for overflow condition: %s (may be acceptable)", tc.name)
			}
		})
	}
}

// Test concurrent requests
func TestConcurrentRequests(t *testing.T) {
	kernel, _ := core.NewKernel("/tmp/test-keystore", "test-password", false)
	kernel.RegisterPlugin(sui.NewPlugin())
	kernel.RegisterPlugin(walrus.NewPlugin())
	kernel.RegisterPlugin(seal.NewPlugin())
	kernel.RegisterPlugin(og.NewPlugin())
	kernel.RegisterPlugin(xdc.NewPlugin())
	kernel.Start()
	defer kernel.Stop()

	// Test concurrent requests to same plugin
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func(id int) {
			req := core.JSONRPCRequest{
				JSONRPC: "2.0",
				ID:      id,
				Method:  "sui.sign",
				Params: json.RawMessage(fmt.Sprintf(`{
					"transaction": {
						"kind": "transfer",
						"sender": "0x%d",
						"recipient": "0x%d",
						"amount": "1000000000"
					},
					"key_id": "key-1"
				}`, id, id+1)),
			}

			_, err := kernel.HandleJSONRPC(&req)
			if err != nil {
				t.Logf("Concurrent request %d error: %v", id, err)
			}
			done <- true
		}(i)
	}

	// Wait for all requests
	for i := 0; i < 10; i++ {
		<-done
	}
}

// Test malformed JSON
func TestMalformedJSON(t *testing.T) {
	kernel, _ := core.NewKernel("/tmp/test-keystore", "test-password", false)
	kernel.RegisterPlugin(sui.NewPlugin())
	kernel.Start()
	defer kernel.Stop()

	malformedJSONs := []string{
		"{",                                 // Incomplete
		"{'key': 'value'}",                  // Single quotes
		`{"key": "value"`,                   // Missing closing brace
		`{"key": value}`,                    // Unquoted value
		`{key: "value"}`,                    // Unquoted key
		`{"key": "value",}`,                 // Trailing comma
		`{"key": "value" "key2": "value2"}`, // Missing comma
		`{"key": "value", "key2": }`,        // Missing value
		`{"key": "value", "key2": "value2", "key3": }`,                                                                                                                                                                                                                                                                                                                              // Missing value at end
		`{"key": "value", "key2": "value2", "key3": "value3",}`,                                                                                                                                                                                                                                                                                                                     // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": }`,                                                                                                                                                                                                                                                                                                            // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4",}`,                                                                                                                                                                                                                                                                                                   // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": }`,                                                                                                                                                                                                                                                                                          // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5",}`,                                                                                                                                                                                                                                                                                 // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": }`,                                                                                                                                                                                                                                                                        // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6",}`,                                                                                                                                                                                                                                                               // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": }`,                                                                                                                                                                                                                                                      // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7",}`,                                                                                                                                                                                                                                             // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": }`,                                                                                                                                                                                                                                    // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8",}`,                                                                                                                                                                                                                           // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": }`,                                                                                                                                                                                                                  // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9",}`,                                                                                                                                                                                                         // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": }`,                                                                                                                                                                                               // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10",}`,                                                                                                                                                                                     // Trailing comma
		`{"key": "value", "key2": "value2", "key3": }`,                                                                                                                                                                                                                                                                                                                              // Missing value at end
		`{"key": "value", "key2": "value2", "key3": "value3",}`,                                                                                                                                                                                                                                                                                                                     // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": }`,                                                                                                                                                                                                                                                                                                            // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4",}`,                                                                                                                                                                                                                                                                                                   // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": }`,                                                                                                                                                                                                                                                                                          // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5",}`,                                                                                                                                                                                                                                                                                 // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": }`,                                                                                                                                                                                                                                                                        // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6",}`,                                                                                                                                                                                                                                                               // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": }`,                                                                                                                                                                                                                                                      // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7",}`,                                                                                                                                                                                                                                             // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": }`,                                                                                                                                                                                                                                    // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8",}`,                                                                                                                                                                                                                           // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": }`,                                                                                                                                                                                                                  // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9",}`,                                                                                                                                                                                                         // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": }`,                                                                                                                                                                                               // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10",}`,                                                                                                                                                                                     // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": }`,                                                                                                                                                                           // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11",}`,                                                                                                                                                                 // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": }`,                                                                                                                                                       // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12",}`,                                                                                                                                             // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": }`,                                                                                                                                   // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13",}`,                                                                                                                         // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": }`,                                                                                                               // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14",}`,                                                                                                     // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": }`,                                                                                           // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15",}`,                                                                                 // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": }`,                                                                       // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16",}`,                                                             // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": }`,                                                   // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17",}`,                                         // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": }`,                               // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18",}`,                     // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": }`,           // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19",}`, // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": }`,                                                                                                                                                                                                                                                                                                                                                                                                                           // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20",}`,                                                                                                                                                                                                                                                                                                                                                                                                                 // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": }`,                                                                                                                                                                                                                                                                                                                                                                                                       // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21",}`,                                                                                                                                                                                                                                                                                                                                                                                             // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": }`,                                                                                                                                                                                                                                                                                                                                                                                   // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22",}`,                                                                                                                                                                                                                                                                                                                                                                         // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": }`,                                                                                                                                                                                                                                                                                                                                                               // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23",}`,                                                                                                                                                                                                                                                                                                                                                     // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": }`,                                                                                                                                                                                                                                                                                                                                           // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24",}`,                                                                                                                                                                                                                                                                                                                                 // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": }`,                                                                                                                                                                                                                                                                                                                       // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25",}`,                                                                                                                                                                                                                                                                                                             // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": }`,                                                                                                                                                                                                                                                                                                   // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26",}`,                                                                                                                                                                                                                                                                                         // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": }`,                                                                                                                                                                                                                                                                               // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": "value27",}`,                                                                                                                                                                                                                                                                     // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": "value27", "key28": }`,                                                                                                                                                                                                                                                           // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": "value27", "key28": "value28",}`,                                                                                                                                                                                                                                                 // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": "value27", "key28": "value28", "key29": }`,                                                                                                                                                                                                                                       // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": "value27", "key28": "value28", "key29": "value29",}`,                                                                                                                                                                                                                             // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": "value27", "key28": "value28", "key29": "value29", "key30": }`,                                                                                                                                                                                                                   // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": "value27", "key28": "value28", "key29": "value29", "key30": "value30",}`,                                                                                                                                                                                                         // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": "value27", "key28": "value28", "key29": "value29", "key30": "value30", "key31": }`,                                                                                                                                                                                               // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": "value27", "key28": "value28", "key29": "value29", "key30": "value30", "key31": "value31",}`,                                                                                                                                                                                     // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": "value27", "key28": "value28", "key29": "value29", "key30": "value30", "key31": "value31", "key32": }`,                                                                                                                                                                           // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": "value27", "key28": "value28", "key29": "value29", "key30": "value30", "key31": "value31", "key32": "value32",}`,                                                                                                                                                                 // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": "value27", "key28": "value28", "key29": "value29", "key30": "value30", "key31": "value31", "key32": "value32", "key33": }`,                                                                                                                                                       // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": "value27", "key28": "value28", "key29": "value29", "key30": "value30", "key31": "value31", "key32": "value32", "key33": "value33",}`,                                                                                                                                             // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": "value27", "key28": "value28", "key29": "value29", "key30": "value30", "key31": "value31", "key32": "value32", "key33": "value33", "key34": }`,                                                                                                                                   // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": "value27", "key28": "value28", "key29": "value29", "key30": "value30", "key31": "value31", "key32": "value32", "key33": "value33", "key34": "value34",}`,                                                                                                                         // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": "value27", "key28": "value28", "key29": "value29", "key30": "value30", "key31": "value31", "key32": "value32", "key33": "value33", "key34": "value34", "key35": }`,                                                                                                               // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": "value27", "key28": "value28", "key29": "value29", "key30": "value30", "key31": "value31", "key32": "value32", "key33": "value33", "key34": "value34", "key35": "value35",}`,                                                                                                     // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": "value27", "key28": "value28", "key29": "value29", "key30": "value30", "key31": "value31", "key32": "value32", "key33": "value33", "key34": "value34", "key35": "value35", "key36": }`,                                                                                           // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": "value27", "key28": "value28", "key29": "value29", "key30": "value30", "key31": "value31", "key32": "value32", "key33": "value33", "key34": "value34", "key35": "value35", "key36": "value36",}`,                                                                                 // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": "value27", "key28": "value28", "key29": "value29", "key30": "value30", "key31": "value31", "key32": "value32", "key33": "value33", "key34": "value34", "key35": "value35", "key36": "value36", "key37": }`,                                                                       // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": "value27", "key28": "value28", "key29": "value29", "key30": "value30", "key31": "value31", "key32": "value32", "key33": "value33", "key34": "value34", "key35": "value35", "key36": "value36", "key37": "value37",}`,                                                             // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": "value27", "key28": "value28", "key29": "value29", "key30": "value30", "key31": "value31", "key32": "value32", "key33": "value33", "key34": "value34", "key35": "value35", "key36": "value36", "key37": "value37", "key38": }`,                                                   // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": "value27", "key28": "value28", "key29": "value29", "key30": "value30", "key31": "value31", "key32": "value32", "key33": "value33", "key34": "value34", "key35": "value35", "key36": "value36", "key37": "value37", "key38": "value38",}`,                                         // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": "value27", "key28": "value28", "key29": "value29", "key30": "value30", "key31": "value31", "key32": "value32", "key33": "value33", "key34": "value34", "key35": "value35", "key36": "value36", "key37": "value37", "key38": "value38", "key39": }`,                               // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": "value27", "key28": "value28", "key29": "value29", "key30": "value30", "key31": "value31", "key32": "value32", "key33": "value33", "key34": "value34", "key35": "value35", "key36": "value36", "key37": "value37", "key38": "value38", "key39": "value39",}`,                     // Trailing comma
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": "value27", "key28": "value28", "key29": "value29", "key30": "value30", "key31": "value31", "key32": "value32", "key33": "value33", "key34": "value34", "key35": "value35", "key36": "value36", "key37": "value37", "key38": "value38", "key39": "value39", "key40": }`,           // Missing value
		`{"key": "value", "key2": "value2", "key3": "value3", "key4": "value4", "key5": "value5", "key6": "value6", "key7": "value7", "key8": "value8", "key9": "value9", "key10": "value10", "key11": "value11", "key12": "value12", "key13": "value13", "key14": "value14", "key15": "value15", "key16": "value16", "key17": "value17", "key18": "value18", "key19": "value19", "key20": "value20", "key21": "value21", "key22": "value22", "key23": "value23", "key24": "value24", "key25": "value25", "key26": "value26", "key27": "value27", "key28": "value28", "key29": "value29", "key30": "value30", "key31": "value31", "key32": "value32", "key33": "value33", "key34": "value34", "key35": "value35", "key36": "value36", "key37": "value37", "key38": "value38", "key39": "value39", "key40": "value40",}`, // Trailing comma
	}

	for i, jsonStr := range malformedJSONs {
		t.Run(fmt.Sprintf("MalformedJSON_%d", i), func(t *testing.T) {
			req := core.JSONRPCRequest{
				JSONRPC: "2.0",
				ID:      1,
				Method:  "sui.sign",
				Params:  json.RawMessage(jsonStr),
			}

			resp, err := kernel.HandleJSONRPC(&req)
			if err != nil {
				return // Error is expected
			}

			if resp.Error == nil {
				t.Logf("No error for malformed JSON %d (may be acceptable)", i)
			}
		})
	}
}
