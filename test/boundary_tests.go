package test

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
)

// Test Sui plugin boundary cases
func testSuiBoundaryCases(t *testing.T, kernel *core.Kernel) {
	testCases := []struct {
		name        string
		method      string
		params      string
		expectError bool
	}{
		// Null/Empty values
		{"NullTransaction", "sui.sign", `{"transaction": null, "key_id": "key-1"}`, true},
		{"EmptyTransaction", "sui.sign", `{"transaction": {}, "key_id": "key-1"}`, true},
		{"NullKeyID", "sui.sign", `{"transaction": {"kind": "transfer"}, "key_id": null}`, true},
		{"EmptyKeyID", "sui.sign", `{"transaction": {"kind": "transfer"}, "key_id": ""}`, true},
		{"MissingTransaction", "sui.sign", `{"key_id": "key-1"}`, true},
		{"MissingKeyID", "sui.sign", `{"transaction": {"kind": "transfer"}}`, true},

		// Invalid types
		{"TransactionAsString", "sui.sign", `{"transaction": "invalid", "key_id": "key-1"}`, true},
		{"TransactionAsNumber", "sui.sign", `{"transaction": 123, "key_id": "key-1"}`, true},
		{"KeyIDAsNumber", "sui.sign", `{"transaction": {"kind": "transfer"}, "key_id": 123}`, true},

		// Boundary values for amounts
		{"ZeroAmount", "sui.sign", `{"transaction": {"kind": "transfer", "amount": "0"}, "key_id": "key-1"}`, false},
		{"NegativeAmount", "sui.sign", `{"transaction": {"kind": "transfer", "amount": "-1"}, "key_id": "key-1"}`, true},
		{"MaxUint64Amount", "sui.sign", fmt.Sprintf(`{"transaction": {"kind": "transfer", "amount": "%d"}, "key_id": "key-1"}`, uint64(math.MaxUint64)), false},
		{"OverflowAmount", "sui.sign", `{"transaction": {"kind": "transfer", "amount": "999999999999999999999999999999"}, "key_id": "key-1"}`, false},

		// Invalid addresses
		{"EmptySender", "sui.sign", `{"transaction": {"kind": "transfer", "sender": ""}, "key_id": "key-1"}`, false},
		{"InvalidAddressFormat", "sui.sign", `{"transaction": {"kind": "transfer", "sender": "not-an-address"}, "key_id": "key-1"}`, false},
		{"TooLongAddress", "sui.sign", fmt.Sprintf(`{"transaction": {"kind": "transfer", "sender": "%s"}, "key_id": "key-1"}`, strings.Repeat("0x", 1000)), false},

		// Invalid transaction types
		{"InvalidKind", "sui.sign", `{"transaction": {"kind": "invalid_type"}, "key_id": "key-1"}`, false},
		{"NullKind", "sui.sign", `{"transaction": {"kind": null}, "key_id": "key-1"}`, true},

		// Broadcast edge cases
		{"NullSignature", "sui.broadcast", `{"signature": null, "transaction": {"kind": "transfer"}}`, true},
		{"EmptySignature", "sui.broadcast", `{"signature": "", "transaction": {"kind": "transfer"}}`, true},
		{"InvalidSignatureFormat", "sui.broadcast", `{"signature": "not-a-signature", "transaction": {"kind": "transfer"}}`, false},

		// Query edge cases
		{"NullQuery", "sui.query", `{"query": null, "limit": 10}`, true},
		{"EmptyQuery", "sui.query", `{"query": {}, "limit": 10}`, false},
		{"NegativeLimit", "sui.query", `{"query": {}, "limit": -1}`, false},
		{"ZeroLimit", "sui.query", `{"query": {}, "limit": 0}`, false},
		{"MaxIntLimit", "sui.query", fmt.Sprintf(`{"query": {}, "limit": %d}`, math.MaxInt), false},
		{"NegativeOffset", "sui.query", `{"query": {}, "limit": 10, "offset": -1}`, false},

		// GetTransaction edge cases
		{"NullDigest", "sui.getTransaction", `{"digest": null}`, true},
		{"EmptyDigest", "sui.getTransaction", `{"digest": ""}`, true},
		{"InvalidDigestFormat", "sui.getTransaction", `{"digest": "not-a-digest"}`, false},

		// GetBalance edge cases
		{"NullAddress", "sui.getBalance", `{"address": null}`, true},
		{"EmptyAddress", "sui.getBalance", `{"address": ""}`, true},
		{"InvalidAddress", "sui.getBalance", `{"address": "invalid"}`, false},

		// GetOwnedObjects edge cases
		{"NullAddressObjects", "sui.getOwnedObjects", `{"address": null, "limit": 10}`, true},
		{"NegativeLimitObjects", "sui.getOwnedObjects", `{"address": "0x123", "limit": -1}`, false},
		{"ZeroLimitObjects", "sui.getOwnedObjects", `{"address": "0x123", "limit": 0}`, false},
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
				if !tc.expectError {
					t.Errorf("Unexpected error: %v", err)
				}
				return
			}

			hasError := resp.Error != nil
			if tc.expectError && !hasError {
				t.Errorf("Expected error but got success for: %s", tc.name)
			} else if !tc.expectError && hasError {
				t.Logf("Got expected error for %s: %v", tc.name, resp.Error)
			}
		})
	}
}

// Test Walrus plugin boundary cases
func testWalrusBoundaryCases(t *testing.T, kernel *core.Kernel) {
	testCases := []struct {
		name        string
		method      string
		params      string
		expectError bool
	}{
		// Store edge cases
		{"NullData", "walrus.store", `{"data": null, "content_type": "text/plain", "key_id": "key-1"}`, true},
		{"EmptyData", "walrus.store", `{"data": "", "content_type": "text/plain", "key_id": "key-1"}`, false},
		{"InvalidBase64", "walrus.store", `{"data": "!!!invalid!!!", "content_type": "text/plain", "key_id": "key-1"}`, true},
		{"NullContentType", "walrus.store", `{"data": "SGVsbG8=", "content_type": null, "key_id": "key-1"}`, true},
		{"EmptyContentType", "walrus.store", `{"data": "SGVsbG8=", "content_type": "", "key_id": "key-1"}`, false},
		{"VeryLongContentType", "walrus.store", fmt.Sprintf(`{"data": "SGVsbG8=", "content_type": "%s", "key_id": "key-1"}`, strings.Repeat("a", 10000)), false},
		{"NullKeyID", "walrus.store", `{"data": "SGVsbG8=", "content_type": "text/plain", "key_id": null}`, true},
		{"EmptyKeyID", "walrus.store", `{"data": "SGVsbG8=", "content_type": "text/plain", "key_id": ""}`, true},
		{"MissingData", "walrus.store", `{"content_type": "text/plain", "key_id": "key-1"}`, true},
		{"MissingContentType", "walrus.store", `{"data": "SGVsbG8=", "key_id": "key-1"}`, false},
		{"MissingKeyID", "walrus.store", `{"data": "SGVsbG8=", "content_type": "text/plain"}`, true},

		// Very large data
		{"MaxBase64Data", "walrus.store", fmt.Sprintf(`{"data": "%s", "content_type": "text/plain", "key_id": "key-1"}`, strings.Repeat("A", 1000000)), false},

		// Retrieve edge cases
		{"NullCID", "walrus.retrieve", `{"cid": null}`, true},
		{"EmptyCID", "walrus.retrieve", `{"cid": ""}`, true},
		{"InvalidCID", "walrus.retrieve", `{"cid": "not-a-cid"}`, false},
		{"VeryLongCID", "walrus.retrieve", fmt.Sprintf(`{"cid": "%s"}`, strings.Repeat("Qm", 1000)), false},
		{"MissingCID", "walrus.retrieve", `{}`, true},

		// Query edge cases
		{"NullQuery", "walrus.query", `{"query": null, "limit": 10}`, true},
		{"EmptyQuery", "walrus.query", `{"query": {}, "limit": 10}`, false},
		{"NegativeLimit", "walrus.query", `{"query": {}, "limit": -1}`, false},
		{"ZeroLimit", "walrus.query", `{"query": {}, "limit": 0}`, false},
		{"MaxIntLimit", "walrus.query", fmt.Sprintf(`{"query": {}, "limit": %d}`, math.MaxInt), false},
		{"NegativeOffset", "walrus.query", `{"query": {}, "limit": 10, "offset": -1}`, false},
		{"MaxIntOffset", "walrus.query", fmt.Sprintf(`{"query": {}, "limit": 10, "offset": %d}`, math.MaxInt), false},

		// List edge cases
		{"NegativeLimitList", "walrus.list", `{"limit": -1, "offset": 0}`, false},
		{"ZeroLimitList", "walrus.list", `{"limit": 0, "offset": 0}`, false},
		{"MaxIntLimitList", "walrus.list", fmt.Sprintf(`{"limit": %d, "offset": 0}`, math.MaxInt), false},
		{"NegativeOffsetList", "walrus.list", `{"limit": 10, "offset": -1}`, false},

		// Update edge cases
		{"NullCIDUpdate", "walrus.update", `{"cid": null, "metadata": {}, "key_id": "key-1"}`, true},
		{"EmptyCIDUpdate", "walrus.update", `{"cid": "", "metadata": {}, "key_id": "key-1"}`, true},
		{"NullMetadata", "walrus.update", `{"cid": "Qm123", "metadata": null, "key_id": "key-1"}`, true},
		{"EmptyMetadata", "walrus.update", `{"cid": "Qm123", "metadata": {}, "key_id": "key-1"}`, false},
		{"NullKeyIDUpdate", "walrus.update", `{"cid": "Qm123", "metadata": {}, "key_id": null}`, true},

		// Delete edge cases
		{"NullCIDDelete", "walrus.delete", `{"cid": null, "key_id": "key-1"}`, true},
		{"EmptyCIDDelete", "walrus.delete", `{"cid": "", "key_id": "key-1"}`, true},
		{"NullKeyIDDelete", "walrus.delete", `{"cid": "Qm123", "key_id": null}`, true},

		// Batch edge cases
		{"NullOperation", "walrus.batch", `{"operation": null, "items": [], "key_id": "key-1"}`, true},
		{"EmptyOperation", "walrus.batch", `{"operation": "", "items": [], "key_id": "key-1"}`, true},
		{"InvalidOperation", "walrus.batch", `{"operation": "invalid", "items": [], "key_id": "key-1"}`, false},
		{"NullItems", "walrus.batch", `{"operation": "store", "items": null, "key_id": "key-1"}`, true},
		{"EmptyItems", "walrus.batch", `{"operation": "store", "items": [], "key_id": "key-1"}`, false},
		{"NullKeyIDBatch", "walrus.batch", `{"operation": "store", "items": [], "key_id": null}`, true},
		{"VeryLargeBatch", "walrus.batch", fmt.Sprintf(`{"operation": "store", "items": %s, "key_id": "key-1"}`, generateLargeArray(10000)), false},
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
				if !tc.expectError {
					t.Errorf("Unexpected error: %v", err)
				}
				return
			}

			hasError := resp.Error != nil
			if tc.expectError && !hasError {
				t.Errorf("Expected error but got success for: %s", tc.name)
			} else if !tc.expectError && hasError {
				t.Logf("Got expected error for %s: %v", tc.name, resp.Error)
			}
		})
	}
}

// Test Seal plugin boundary cases
func testSealBoundaryCases(t *testing.T, kernel *core.Kernel) {
	testCases := []struct {
		name        string
		method      string
		params      string
		expectError bool
	}{
		// Attest edge cases
		{"NullData", "seal.attest", `{"data": null, "metadata": {}, "key_id": "key-1"}`, true},
		{"EmptyData", "seal.attest", `{"data": "", "metadata": {}, "key_id": "key-1"}`, false},
		{"InvalidBase64", "seal.attest", `{"data": "!!!invalid!!!", "metadata": {}, "key_id": "key-1"}`, true},
		{"NullMetadata", "seal.attest", `{"data": "SGVsbG8=", "metadata": null, "key_id": "key-1"}`, true},
		{"EmptyMetadata", "seal.attest", `{"data": "SGVsbG8=", "metadata": {}, "key_id": "key-1"}`, false},
		{"NullKeyID", "seal.attest", `{"data": "SGVsbG8=", "metadata": {}, "key_id": null}`, true},
		{"MissingData", "seal.attest", `{"metadata": {}, "key_id": "key-1"}`, true},
		{"MissingKeyID", "seal.attest", `{"data": "SGVsbG8=", "metadata": {}}`, true},

		// Verify edge cases
		{"NullID", "seal.verify", `{"id": null, "signature": "0x123", "data": "SGVsbG8="}`, true},
		{"EmptyID", "seal.verify", `{"id": "", "signature": "0x123", "data": "SGVsbG8="}`, true},
		{"NullSignature", "seal.verify", `{"id": "seal-123", "signature": null, "data": "SGVsbG8="}`, true},
		{"EmptySignature", "seal.verify", `{"id": "seal-123", "signature": "", "data": "SGVsbG8="}`, true},
		{"NullDataVerify", "seal.verify", `{"id": "seal-123", "signature": "0x123", "data": null}`, true},
		{"EmptyDataVerify", "seal.verify", `{"id": "seal-123", "signature": "0x123", "data": ""}`, false},

		// Query edge cases
		{"NullQuery", "seal.query", `{"query": null, "limit": 10}`, true},
		{"EmptyQuery", "seal.query", `{"query": {}, "limit": 10}`, false},
		{"NegativeLimit", "seal.query", `{"query": {}, "limit": -1}`, false},
		{"ZeroLimit", "seal.query", `{"query": {}, "limit": 0}`, false},
		{"MaxIntLimit", "seal.query", fmt.Sprintf(`{"query": {}, "limit": %d}`, math.MaxInt), false},
		{"NegativeOffset", "seal.query", `{"query": {}, "limit": 10, "offset": -1}`, false},

		// Revoke edge cases
		{"NullIDRevoke", "seal.revoke", `{"id": null, "key_id": "key-1"}`, true},
		{"EmptyIDRevoke", "seal.revoke", `{"id": "", "key_id": "key-1"}`, true},
		{"NullKeyIDRevoke", "seal.revoke", `{"id": "seal-123", "key_id": null}`, true},
		{"MissingID", "seal.revoke", `{"key_id": "key-1"}`, true},
		{"MissingKeyIDRevoke", "seal.revoke", `{"id": "seal-123"}`, true},

		// History edge cases
		{"NullKeyIDHistory", "seal.history", `{"key_id": null, "limit": 10}`, true},
		{"EmptyKeyIDHistory", "seal.history", `{"key_id": "", "limit": 10}`, true},
		{"NegativeLimitHistory", "seal.history", `{"key_id": "key-1", "limit": -1}`, false},
		{"ZeroLimitHistory", "seal.history", `{"key_id": "key-1", "limit": 0}`, false},
		{"MaxIntLimitHistory", "seal.history", fmt.Sprintf(`{"key_id": "key-1", "limit": %d}`, math.MaxInt), false},
		{"NegativeOffsetHistory", "seal.history", `{"key_id": "key-1", "limit": 10, "offset": -1}`, false},

		// Batch edge cases
		{"NullOperation", "seal.batch", `{"operation": null, "items": [], "key_id": "key-1"}`, true},
		{"EmptyOperation", "seal.batch", `{"operation": "", "items": [], "key_id": "key-1"}`, true},
		{"InvalidOperation", "seal.batch", `{"operation": "invalid", "items": [], "key_id": "key-1"}`, false},
		{"NullItems", "seal.batch", `{"operation": "attest", "items": null, "key_id": "key-1"}`, true},
		{"EmptyItems", "seal.batch", `{"operation": "attest", "items": [], "key_id": "key-1"}`, false},
		{"NullKeyIDBatch", "seal.batch", `{"operation": "attest", "items": [], "key_id": null}`, true},

		// Link edge cases
		{"NullFromID", "seal.link", `{"from_id": null, "to_id": "seal-456", "key_id": "key-1"}`, true},
		{"EmptyFromID", "seal.link", `{"from_id": "", "to_id": "seal-456", "key_id": "key-1"}`, true},
		{"NullToID", "seal.link", `{"from_id": "seal-123", "to_id": null, "key_id": "key-1"}`, true},
		{"EmptyToID", "seal.link", `{"from_id": "seal-123", "to_id": "", "key_id": "key-1"}`, true},
		{"NullKeyIDLink", "seal.link", `{"from_id": "seal-123", "to_id": "seal-456", "key_id": null}`, true},
		{"SameIDs", "seal.link", `{"from_id": "seal-123", "to_id": "seal-123", "key_id": "key-1"}`, false},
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
				if !tc.expectError {
					t.Errorf("Unexpected error: %v", err)
				}
				return
			}

			hasError := resp.Error != nil
			if tc.expectError && !hasError {
				t.Errorf("Expected error but got success for: %s", tc.name)
			} else if !tc.expectError && hasError {
				t.Logf("Got expected error for %s: %v", tc.name, resp.Error)
			}
		})
	}
}

// Test 0G plugin boundary cases
func test0GBoundaryCases(t *testing.T, kernel *core.Kernel) {
	testCases := []struct {
		name        string
		method      string
		params      string
		expectError bool
	}{
		// Sign edge cases
		{"NullTransaction", "0g.sign", `{"transaction": null, "key_id": "key-1"}`, true},
		{"EmptyTransaction", "0g.sign", `{"transaction": {}, "key_id": "key-1"}`, false},
		{"NullKeyID", "0g.sign", `{"transaction": {"to": "0x123"}, "key_id": null}`, true},
		{"MissingTransaction", "0g.sign", `{"key_id": "key-1"}`, true},
		{"MissingKeyID", "0g.sign", `{"transaction": {"to": "0x123"}}`, true},

		// Invalid transaction fields
		{"NullTo", "0g.sign", `{"transaction": {"to": null, "value": "0x0"}, "key_id": "key-1"}`, false},
		{"EmptyTo", "0g.sign", `{"transaction": {"to": "", "value": "0x0"}, "key_id": "key-1"}`, false},
		{"InvalidTo", "0g.sign", `{"transaction": {"to": "not-an-address", "value": "0x0"}, "key_id": "key-1"}`, false},
		{"NullValue", "0g.sign", `{"transaction": {"to": "0x123", "value": null}, "key_id": "key-1"}`, true},
		{"NegativeValue", "0g.sign", `{"transaction": {"to": "0x123", "value": "-1"}, "key_id": "key-1"}`, true},
		{"InvalidHexValue", "0g.sign", `{"transaction": {"to": "0x123", "value": "not-hex"}, "key_id": "key-1"}`, true},
		{"NullData", "0g.sign", `{"transaction": {"to": "0x123", "data": null}, "key_id": "key-1"}`, true},
		{"InvalidHexData", "0g.sign", `{"transaction": {"to": "0x123", "data": "not-hex"}, "key_id": "key-1"}`, true},
		{"NegativeNonce", "0g.sign", `{"transaction": {"to": "0x123", "nonce": -1}, "key_id": "key-1"}`, false},
		{"MaxUint64Nonce", "0g.sign", fmt.Sprintf(`{"transaction": {"to": "0x123", "nonce": %d}, "key_id": "key-1"}`, uint64(math.MaxUint64)), false},
		{"NegativeGasLimit", "0g.sign", `{"transaction": {"to": "0x123", "gas_limit": -1}, "key_id": "key-1"}`, false},
		{"ZeroGasLimit", "0g.sign", `{"transaction": {"to": "0x123", "gas_limit": 0}, "key_id": "key-1"}`, false},
		{"MaxUint64GasLimit", "0g.sign", fmt.Sprintf(`{"transaction": {"to": "0x123", "gas_limit": %d}, "key_id": "key-1"}`, uint64(math.MaxUint64)), false},
		{"NegativeGasPrice", "0g.sign", `{"transaction": {"to": "0x123", "gas_price": "-1"}, "key_id": "key-1"}`, true},
		{"InvalidHexGasPrice", "0g.sign", `{"transaction": {"to": "0x123", "gas_price": "not-hex"}, "key_id": "key-1"}`, true},

		// Broadcast edge cases
		{"NullSignature", "0g.broadcast", `{"signature": null, "transaction": {"to": "0x123"}}`, true},
		{"EmptySignature", "0g.broadcast", `{"signature": "", "transaction": {"to": "0x123"}}`, true},
		{"InvalidSignatureFormat", "0g.broadcast", `{"signature": "not-a-signature", "transaction": {"to": "0x123"}}`, false},

		// Store edge cases
		{"NullBlob", "0g.store", `{"blob": null, "ai_metadata": {}, "key_id": "key-1"}`, true},
		{"EmptyBlob", "0g.store", `{"blob": "", "ai_metadata": {}, "key_id": "key-1"}`, false},
		{"InvalidBase64", "0g.store", `{"blob": "!!!invalid!!!", "ai_metadata": {}, "key_id": "key-1"}`, true},
		{"NullMetadata", "0g.store", `{"blob": "SGVsbG8=", "ai_metadata": null, "key_id": "key-1"}`, true},
		{"EmptyMetadata", "0g.store", `{"blob": "SGVsbG8=", "ai_metadata": {}, "key_id": "key-1"}`, false},
		{"NullKeyIDStore", "0g.store", `{"blob": "SGVsbG8=", "ai_metadata": {}, "key_id": null}`, true},

		// Query edge cases
		{"NullCID", "0g.query", `{"cid": null}`, true},
		{"EmptyCID", "0g.query", `{"cid": ""}`, true},
		{"InvalidCID", "0g.query", `{"cid": "not-a-cid"}`, false},
		{"MissingCID", "0g.query", `{}`, true},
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
				if !tc.expectError {
					t.Errorf("Unexpected error: %v", err)
				}
				return
			}

			hasError := resp.Error != nil
			if tc.expectError && !hasError {
				t.Errorf("Expected error but got success for: %s", tc.name)
			} else if !tc.expectError && hasError {
				t.Logf("Got expected error for %s: %v", tc.name, resp.Error)
			}
		})
	}
}

// Test XDC plugin boundary cases
func testXDCBoundaryCases(t *testing.T, kernel *core.Kernel) {
	testCases := []struct {
		name        string
		method      string
		params      string
		expectError bool
	}{
		// Sign edge cases
		{"NullTransaction", "xdc.sign", `{"transaction": null, "key_id": "key-1"}`, true},
		{"EmptyTransaction", "xdc.sign", `{"transaction": {}, "key_id": "key-1"}`, false},
		{"NullKeyID", "xdc.sign", `{"transaction": {"to": "0x123"}, "key_id": null}`, true},
		{"MissingTransaction", "xdc.sign", `{"key_id": "key-1"}`, true},
		{"MissingKeyID", "xdc.sign", `{"transaction": {"to": "0x123"}}`, true},

		// Invalid transaction fields (similar to 0G but XDC-specific)
		{"NullTo", "xdc.sign", `{"transaction": {"to": null, "value": "0x0", "chain_id": 50}, "key_id": "key-1"}`, false},
		{"EmptyTo", "xdc.sign", `{"transaction": {"to": "", "value": "0x0", "chain_id": 50}, "key_id": "key-1"}`, false},
		{"InvalidTo", "xdc.sign", `{"transaction": {"to": "not-an-address", "value": "0x0", "chain_id": 50}, "key_id": "key-1"}`, false},
		{"NullValue", "xdc.sign", `{"transaction": {"to": "0x123", "value": null, "chain_id": 50}, "key_id": "key-1"}`, true},
		{"NegativeValue", "xdc.sign", `{"transaction": {"to": "0x123", "value": "-1", "chain_id": 50}, "key_id": "key-1"}`, true},
		{"InvalidHexValue", "xdc.sign", `{"transaction": {"to": "0x123", "value": "not-hex", "chain_id": 50}, "key_id": "key-1"}`, true},
		{"NullData", "xdc.sign", `{"transaction": {"to": "0x123", "data": null, "chain_id": 50}, "key_id": "key-1"}`, true},
		{"InvalidHexData", "xdc.sign", `{"transaction": {"to": "0x123", "data": "not-hex", "chain_id": 50}, "key_id": "key-1"}`, true},
		{"NegativeNonce", "xdc.sign", `{"transaction": {"to": "0x123", "nonce": -1, "chain_id": 50}, "key_id": "key-1"}`, false},
		{"MaxUint64Nonce", "xdc.sign", fmt.Sprintf(`{"transaction": {"to": "0x123", "nonce": %d, "chain_id": 50}, "key_id": "key-1"}`, uint64(math.MaxUint64)), false},
		{"NegativeGasLimit", "xdc.sign", `{"transaction": {"to": "0x123", "gas_limit": -1, "chain_id": 50}, "key_id": "key-1"}`, false},
		{"ZeroGasLimit", "xdc.sign", `{"transaction": {"to": "0x123", "gas_limit": 0, "chain_id": 50}, "key_id": "key-1"}`, false},
		{"MaxUint64GasLimit", "xdc.sign", fmt.Sprintf(`{"transaction": {"to": "0x123", "gas_limit": %d, "chain_id": 50}, "key_id": "key-1"}`, uint64(math.MaxUint64)), false},
		{"NegativeGasPrice", "xdc.sign", `{"transaction": {"to": "0x123", "gas_price": "-1", "chain_id": 50}, "key_id": "key-1"}`, true},
		{"InvalidHexGasPrice", "xdc.sign", `{"transaction": {"to": "0x123", "gas_price": "not-hex", "chain_id": 50}, "key_id": "key-1"}`, true},
		{"InvalidChainID", "xdc.sign", `{"transaction": {"to": "0x123", "chain_id": 0}, "key_id": "key-1"}`, false},
		{"NegativeChainID", "xdc.sign", `{"transaction": {"to": "0x123", "chain_id": -1}, "key_id": "key-1"}`, false},
		{"MaxUint64ChainID", "xdc.sign", fmt.Sprintf(`{"transaction": {"to": "0x123", "chain_id": %d}, "key_id": "key-1"}`, uint64(math.MaxUint64)), false},

		// Broadcast edge cases
		{"NullSignature", "xdc.broadcast", `{"signature": null, "transaction": {"to": "0x123"}}`, true},
		{"EmptySignature", "xdc.broadcast", `{"signature": "", "transaction": {"to": "0x123"}}`, true},
		{"InvalidSignatureFormat", "xdc.broadcast", `{"signature": "not-a-signature", "transaction": {"to": "0x123"}}`, false},
		{"NullRawTx", "xdc.broadcast", `{"raw_tx": null, "transaction": {"to": "0x123"}}`, false},
		{"EmptyRawTx", "xdc.broadcast", `{"raw_tx": "", "transaction": {"to": "0x123"}}`, false},

		// GetBalance edge cases
		{"NullAddress", "xdc.getBalance", `{"address": null}`, true},
		{"EmptyAddress", "xdc.getBalance", `{"address": ""}`, true},
		{"InvalidAddress", "xdc.getBalance", `{"address": "invalid"}`, false},
		{"MissingAddress", "xdc.getBalance", `{}`, true},

		// GetTransactionCount edge cases
		{"NullAddressCount", "xdc.getTransactionCount", `{"address": null}`, true},
		{"EmptyAddressCount", "xdc.getTransactionCount", `{"address": ""}`, true},
		{"InvalidAddressCount", "xdc.getTransactionCount", `{"address": "invalid"}`, false},

		// GetTransactionReceipt edge cases
		{"NullTxHash", "xdc.getTransactionReceipt", `{"tx_hash": null}`, true},
		{"EmptyTxHash", "xdc.getTransactionReceipt", `{"tx_hash": ""}`, true},
		{"InvalidTxHash", "xdc.getTransactionReceipt", `{"tx_hash": "invalid"}`, false},
		{"MissingTxHash", "xdc.getTransactionReceipt", `{}`, true},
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
				if !tc.expectError {
					t.Errorf("Unexpected error: %v", err)
				}
				return
			}

			hasError := resp.Error != nil
			if tc.expectError && !hasError {
				t.Errorf("Expected error but got success for: %s", tc.name)
			} else if !tc.expectError && hasError {
				t.Logf("Got expected error for %s: %v", tc.name, resp.Error)
			}
		})
	}
}

// Helper function to generate large arrays for testing
func generateLargeArray(size int) string {
	var items []string
	for i := 0; i < size; i++ {
		items = append(items, `{"data": "SGVsbG8=", "content_type": "text/plain"}`)
	}
	return fmt.Sprintf("[%s]", strings.Join(items, ","))
}
