package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
)

func TestHealth(t *testing.T) {
	kernel, _ := core.NewKernel("/tmp/test-keystore", "test-password", false)
	handlers := NewHandlers(kernel)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	handlers.Health(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]string
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if response["status"] != "healthy" {
		t.Errorf("Expected status 'healthy', got '%s'", response["status"])
	}
}

func TestHandleJSONRPC(t *testing.T) {
	kernel, _ := core.NewKernel("/tmp/test-keystore", "test-password", false)
	handlers := NewHandlers(kernel)

	reqBody := core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "sui.sign",
		Params:  json.RawMessage(`{"transaction":{},"key_id":"key-1"}`),
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/jrpc", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handlers.HandleJSONRPC(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

