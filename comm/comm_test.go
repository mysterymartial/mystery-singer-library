package comm

import (
	"encoding/json"
	"testing"
)

func TestJSONRPC(t *testing.T) {
	jrpc := NewJSONRPC()

	// Register test method
	jrpc.RegisterMethod("test.method", func(params json.RawMessage) (json.RawMessage, error) {
		var result struct {
			Message string `json:"message"`
		}
		result.Message = "success"
		return json.Marshal(result)
	})

	// Test request
	req := struct {
		JSONRPC string          `json:"jsonrpc"`
		ID      int             `json:"id"`
		Method  string          `json:"method"`
		Params  json.RawMessage `json:"params"`
	}{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "test.method",
		Params:  json.RawMessage("{}"),
	}

	reqData, _ := json.Marshal(req)
	respData, err := jrpc.HandleRequest(reqData)
	if err != nil {
		t.Fatalf("Failed to handle request: %v", err)
	}

	var resp struct {
		JSONRPC string          `json:"jsonrpc"`
		ID      int             `json:"id"`
		Result  json.RawMessage `json:"result"`
	}

	if err := json.Unmarshal(respData, &resp); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if resp.JSONRPC != "2.0" {
		t.Errorf("Expected jsonrpc 2.0, got %s", resp.JSONRPC)
	}

	if resp.ID != 1 {
		t.Errorf("Expected id 1, got %d", resp.ID)
	}
}

func TestJSONRPCError(t *testing.T) {
	jrpc := NewJSONRPC()

	// Test with non-existent method
	req := struct {
		JSONRPC string `json:"jsonrpc"`
		ID      int    `json:"id"`
		Method  string `json:"method"`
	}{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "nonexistent.method",
	}

	reqData, _ := json.Marshal(req)
	respData, err := jrpc.HandleRequest(reqData)
	if err != nil {
		t.Fatalf("Failed to handle request: %v", err)
	}

	var resp struct {
		JSONRPC string `json:"jsonrpc"`
		ID      int    `json:"id"`
		Error   struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}

	if err := json.Unmarshal(respData, &resp); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if resp.Error.Code != -32601 {
		t.Errorf("Expected error code -32601, got %d", resp.Error.Code)
	}
}










