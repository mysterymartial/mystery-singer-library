package api

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Handlers contains HTTP handlers
type Handlers struct {
	kernel *core.Kernel
}

// NewHandlers creates new handlers
func NewHandlers(kernel *core.Kernel) *Handlers {
	return &Handlers{
		kernel: kernel,
	}
}

// Health handles health check (liveness probe)
func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status": "healthy",
		"time":   time.Now().Format(time.RFC3339),
	})
}

// Readiness handles readiness check (readiness probe)
// Checks if the kernel is started and ready to handle requests
func (h *Handlers) Readiness(w http.ResponseWriter, r *http.Request) {
	// Check if kernel is available and plugins are initialized
	plugins := h.kernel.ListPlugins()
	if len(plugins) == 0 {
		writeJSON(w, http.StatusServiceUnavailable, map[string]interface{}{
			"status": "not_ready",
			"reason": "no_plugins_initialized",
		})
		return
	}
	
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":  "ready",
		"plugins": len(plugins),
		"time":    time.Now().Format(time.RFC3339),
	})
}

// Metrics handles metrics endpoint - returns Prometheus format
func (h *Handlers) Metrics(w http.ResponseWriter, r *http.Request) {
	// Use Prometheus HTTP handler to serve metrics in Prometheus format
	promhttp.Handler().ServeHTTP(w, r)
}

// HandleJSONRPC handles JSON-RPC requests
func (h *Handlers) HandleJSONRPC(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w, r)
		return
	}

	var req core.JSONRPCRequest
	if err := decodeJSONStrict(r, &req); err != nil {
		writeBadRequest(w, r, "invalid request format")
		return
	}

	resp, err := h.kernel.HandleJSONRPC(&req)
	if err != nil {
		// Don't expose internal error details in production
		core.Error("JSON-RPC handler error", map[string]interface{}{
			"error":      err.Error(),
			"request_id": getRequestID(r),
			"method":     req.Method,
		})
		writeInternalError(w, r)
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

// SignSuiTransaction handles Sui transaction signing
func (h *Handlers) SignSuiTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w, r)
		return
	}

	var req struct {
		Transaction map[string]interface{} `json:"transaction"`
		KeyID       string                 `json:"key_id"`
	}

	if err := decodeJSONStrict(r, &req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_request", fmt.Sprintf("invalid request: %v", err), getRequestID(r))
		return
	}
	if req.KeyID == "" {
		writeAPIError(w, http.StatusBadRequest, "invalid_request", "key_id is required", getRequestID(r))
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "sui.sign",
		Params:  params,
	})

	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "internal_error", fmt.Sprintf("internal error: %v", err), getRequestID(r))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(result.Result)
}

// BroadcastSuiTransaction handles Sui transaction broadcasting
func (h *Handlers) BroadcastSuiTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeAPIError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", getRequestID(r))
		return
	}

	var req struct {
		Signature   string                 `json:"signature"`
		Transaction map[string]interface{} `json:"transaction"`
	}

	if err := decodeJSONStrict(r, &req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_request", fmt.Sprintf("invalid request: %v", err), getRequestID(r))
		return
	}
	if req.Signature == "" {
		writeAPIError(w, http.StatusBadRequest, "invalid_request", "signature is required", getRequestID(r))
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "sui.broadcast",
		Params:  params,
	})

	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "internal_error", fmt.Sprintf("internal error: %v", err), getRequestID(r))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(result.Result)
}

// QuerySui handles Sui query
func (h *Handlers) QuerySui(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "sui.query",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// GetSuiTransaction handles Sui transaction retrieval
func (h *Handlers) GetSuiTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "sui.getTransaction",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// GetSuiTransactions handles Sui transaction history
func (h *Handlers) GetSuiTransactions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "sui.getTransactions",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// GetSuiBalance handles Sui balance query
func (h *Handlers) GetSuiBalance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "sui.getBalance",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// GetSuiOwnedObjects handles Sui owned objects query
func (h *Handlers) GetSuiOwnedObjects(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "sui.getOwnedObjects",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// StoreWalrus handles Walrus storage
func (h *Handlers) StoreWalrus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Data        string `json:"data"`
		ContentType string `json:"content_type"`
		KeyID       string `json:"key_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "walrus.store",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// RetrieveWalrus handles Walrus retrieval
func (h *Handlers) RetrieveWalrus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		CID string `json:"cid"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "walrus.retrieve",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// QueryWalrus handles Walrus query
func (h *Handlers) QueryWalrus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "walrus.query",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// ListWalrus handles Walrus list
func (h *Handlers) ListWalrus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "walrus.list",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// UpdateWalrus handles Walrus metadata update
func (h *Handlers) UpdateWalrus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "walrus.update",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// DeleteWalrus handles Walrus deletion
func (h *Handlers) DeleteWalrus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "walrus.delete",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// BatchWalrus handles Walrus batch operations
func (h *Handlers) BatchWalrus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "walrus.batch",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// AttestSeal handles Seal attestation
func (h *Handlers) AttestSeal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Data     string                 `json:"data"`
		Metadata map[string]interface{} `json:"metadata"`
		KeyID    string                 `json:"key_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "seal.attest",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// VerifySeal handles Seal verification
func (h *Handlers) VerifySeal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ID        string `json:"id"`
		Signature string `json:"signature"`
		Data      string `json:"data"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "seal.verify",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// QuerySeal handles Seal query
func (h *Handlers) QuerySeal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "seal.query",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// RevokeSeal handles Seal revocation
func (h *Handlers) RevokeSeal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "seal.revoke",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// HistorySeal handles Seal history
func (h *Handlers) HistorySeal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "seal.history",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// BatchSeal handles Seal batch operations
func (h *Handlers) BatchSeal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "seal.batch",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// LinkSeal handles Seal linking
func (h *Handlers) LinkSeal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "seal.link",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// Sign0GTransaction handles 0G transaction signing
func (h *Handlers) Sign0GTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Transaction map[string]interface{} `json:"transaction"`
		KeyID       string                 `json:"key_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "0g.sign",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// Broadcast0GTransaction handles 0G transaction broadcasting
func (h *Handlers) Broadcast0GTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Signature   string                 `json:"signature"`
		Transaction map[string]interface{} `json:"transaction"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "0g.broadcast",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// Store0G handles 0G DA storage
func (h *Handlers) Store0G(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Blob       string                 `json:"blob"`
		AIMetadata map[string]interface{} `json:"ai_metadata"`
		KeyID      string                 `json:"key_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "0g.store",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// Query0G handles 0G storage query
func (h *Handlers) Query0G(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		CID             string `json:"cid"`
		IncludeMetadata bool   `json:"include_metadata"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "0g.query",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// SignXDCTransaction handles XDC transaction signing
func (h *Handlers) SignXDCTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Transaction map[string]interface{} `json:"transaction"`
		KeyID       string                 `json:"key_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "xdc.sign",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// BroadcastXDCTransaction handles XDC transaction broadcasting
func (h *Handlers) BroadcastXDCTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Signature   string                 `json:"signature"`
		Transaction map[string]interface{} `json:"transaction"`
		RawTx       string                 `json:"raw_tx,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "xdc.broadcast",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// GetXDCBalance handles XDC balance query
func (h *Handlers) GetXDCBalance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Address string `json:"address"`
		Block   string `json:"block,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "xdc.getBalance",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// GetXDCTransactionCount handles XDC transaction count (nonce) query
func (h *Handlers) GetXDCTransactionCount(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Address string `json:"address"`
		Block   string `json:"block,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "xdc.getTransactionCount",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// GetXDCTransactionReceipt handles XDC transaction receipt query
func (h *Handlers) GetXDCTransactionReceipt(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		TxHash string `json:"tx_hash"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "xdc.getTransactionReceipt",
		Params:  params,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// -----------------------------
// Solana handlers
// -----------------------------

// SignSolanaTransaction signs a Solana transaction (base64) and returns signature + signed tx (base64)
func (h *Handlers) SignSolanaTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeAPIError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", getRequestID(r))
		return
	}

	var req struct {
		TransactionBase64 string `json:"transaction_base64"`
		KeyID              string `json:"key_id"`
		SignerIndex        *int   `json:"signer_index,omitempty"`
	}
	if err := decodeJSONStrict(r, &req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_request", fmt.Sprintf("invalid request: %v", err), getRequestID(r))
		return
	}
	if req.TransactionBase64 == "" || req.KeyID == "" {
		writeAPIError(w, http.StatusBadRequest, "invalid_request", "transaction_base64 and key_id are required", getRequestID(r))
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "solana.sign",
		Params:  params,
	})
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "internal_error", fmt.Sprintf("internal error: %v", err), getRequestID(r))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(result.Result)
}

// BroadcastSolanaTransaction broadcasts a signed Solana transaction (base64)
func (h *Handlers) BroadcastSolanaTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeAPIError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", getRequestID(r))
		return
	}

	var req struct {
		TransactionBase64   string `json:"transaction_base64"`
		SkipPreflight       bool   `json:"skip_preflight,omitempty"`
		PreflightCommitment string `json:"preflight_commitment,omitempty"`
	}
	if err := decodeJSONStrict(r, &req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_request", fmt.Sprintf("invalid request: %v", err), getRequestID(r))
		return
	}

	// quick base64 sanity check
	if req.TransactionBase64 == "" {
		writeAPIError(w, http.StatusBadRequest, "invalid_request", "transaction_base64 is required", getRequestID(r))
		return
	}
	if _, err := base64.StdEncoding.DecodeString(req.TransactionBase64); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_request", fmt.Sprintf("invalid transaction_base64: %v", err), getRequestID(r))
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "solana.broadcast",
		Params:  params,
	})
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "internal_error", fmt.Sprintf("internal error: %v", err), getRequestID(r))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(result.Result)
}

// GetSolanaBalance gets SOL balance for an address
func (h *Handlers) GetSolanaBalance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeAPIError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", getRequestID(r))
		return
	}

	var req struct {
		Address    string `json:"address"`
		Commitment string `json:"commitment,omitempty"`
	}
	if err := decodeJSONStrict(r, &req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_request", fmt.Sprintf("invalid request: %v", err), getRequestID(r))
		return
	}
	if req.Address == "" {
		writeAPIError(w, http.StatusBadRequest, "invalid_request", "address is required", getRequestID(r))
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "solana.getBalance",
		Params:  params,
	})
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "internal_error", fmt.Sprintf("internal error: %v", err), getRequestID(r))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(result.Result)
}

// GetSolanaTransaction retrieves a transaction by signature
func (h *Handlers) GetSolanaTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeAPIError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", getRequestID(r))
		return
	}

	var req struct {
		Signature  string `json:"signature"`
		Encoding   string `json:"encoding,omitempty"`
		Commitment string `json:"commitment,omitempty"`
	}
	if err := decodeJSONStrict(r, &req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_request", fmt.Sprintf("invalid request: %v", err), getRequestID(r))
		return
	}
	if req.Signature == "" {
		writeAPIError(w, http.StatusBadRequest, "invalid_request", "signature is required", getRequestID(r))
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "solana.getTransaction",
		Params:  params,
	})
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "internal_error", fmt.Sprintf("internal error: %v", err), getRequestID(r))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(result.Result)
}

// GetSolanaLatestBlockhash gets latest blockhash
func (h *Handlers) GetSolanaLatestBlockhash(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeAPIError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", getRequestID(r))
		return
	}

	var req struct {
		Commitment string `json:"commitment,omitempty"`
	}
	_ = decodeJSONStrict(r, &req)

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "solana.getLatestBlockhash",
		Params:  params,
	})
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "internal_error", fmt.Sprintf("internal error: %v", err), getRequestID(r))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(result.Result)
}

// -----------------------------
// Ethereum handlers
// -----------------------------

func (h *Handlers) SignEthereumTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeAPIError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", getRequestID(r))
		return
	}

	var req struct {
		Transaction map[string]interface{} `json:"transaction"`
		KeyID       string                 `json:"key_id"`
	}
	if err := decodeJSONStrict(r, &req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_request", fmt.Sprintf("invalid request: %v", err), getRequestID(r))
		return
	}
	if req.KeyID == "" {
		writeAPIError(w, http.StatusBadRequest, "invalid_request", "key_id is required", getRequestID(r))
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "ethereum.sign",
		Params:  params,
	})
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "internal_error", fmt.Sprintf("internal error: %v", err), getRequestID(r))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(result.Result)
}

func (h *Handlers) BroadcastEthereumTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeAPIError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", getRequestID(r))
		return
	}

	var req struct {
		Signature   string                 `json:"signature"`
		Transaction map[string]interface{} `json:"transaction"`
		RawTx       string                 `json:"raw_tx,omitempty"`
	}
	if err := decodeJSONStrict(r, &req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_request", fmt.Sprintf("invalid request: %v", err), getRequestID(r))
		return
	}
	if req.RawTx == "" {
		// production: always broadcast raw tx
		writeAPIError(w, http.StatusBadRequest, "invalid_request", "raw_tx is required", getRequestID(r))
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "ethereum.broadcast",
		Params:  params,
	})
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "internal_error", fmt.Sprintf("internal error: %v", err), getRequestID(r))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(result.Result)
}

func (h *Handlers) GetEthereumBalance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Address string `json:"address"`
		Block   string `json:"block,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "ethereum.getBalance",
		Params:  params,
	})
	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

func (h *Handlers) GetEthereumTransactionCount(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Address string `json:"address"`
		Block   string `json:"block,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "ethereum.getTransactionCount",
		Params:  params,
	})
	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

func (h *Handlers) GetEthereumTransactionReceipt(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		TxHash string `json:"tx_hash"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	params, _ := json.Marshal(req)
	result, err := h.kernel.HandleJSONRPC(&core.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "ethereum.getTransactionReceipt",
		Params:  params,
	})
	if err != nil {
		http.Error(w, fmt.Sprintf("Internal error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result.Result)
}

// ImportKey imports an existing private key into the keystore
// Allows users to use their existing wallet private keys
func (h *Handlers) ImportKey(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		KeyID      string            `json:"key_id"`
		PrivateKey string            `json:"private_key"` // Hex string (0x...) or base64
		Metadata   map[string]string `json:"metadata,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	if req.KeyID == "" {
		http.Error(w, "key_id is required", http.StatusBadRequest)
		return
	}

	if req.PrivateKey == "" {
		http.Error(w, "private_key is required", http.StatusBadRequest)
		return
	}

	// Decode private key (supports hex and base64)
	privateKeyBytes, err := decodePrivateKey(req.PrivateKey)
	if err != nil {
		http.Error(w, fmt.Sprintf("Invalid private key format: %v", err), http.StatusBadRequest)
		return
	}

	// Import key into keystore
	enclave := h.kernel.GetEnclave()
	keyPair, err := enclave.ImportKeyPair(req.KeyID, privateKeyBytes, req.Metadata)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to import key: %v", err), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"key_id":     keyPair.ID,
		"public_key": fmt.Sprintf("0x%x", keyPair.PublicKey),
		"created_at": keyPair.CreatedAt,
		"metadata":   keyPair.Metadata,
	})
}

// GenerateKey generates a new key pair
func (h *Handlers) GenerateKey(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		KeyID    string            `json:"key_id"`
		Metadata map[string]string `json:"metadata,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	if req.KeyID == "" {
		http.Error(w, "key_id is required", http.StatusBadRequest)
		return
	}

	// Generate new key pair
	enclave := h.kernel.GetEnclave()
	keyPair, err := enclave.GenerateKeyPair(req.KeyID, req.Metadata)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to generate key: %v", err), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"key_id":     keyPair.ID,
		"public_key": fmt.Sprintf("0x%x", keyPair.PublicKey),
		"created_at": keyPair.CreatedAt,
		"metadata":   keyPair.Metadata,
	})
}

// ListKeys lists all keys in the keystore
func (h *Handlers) ListKeys(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	enclave := h.kernel.GetEnclave()
	keyIDs := enclave.ListKeyPairs()

	// Get details for each key
	keys := make([]map[string]interface{}, 0, len(keyIDs))
	for _, id := range keyIDs {
		keyPair, err := enclave.GetKeyPair(id)
		if err != nil {
			continue
		}
		keys = append(keys, map[string]interface{}{
			"key_id":     keyPair.ID,
			"public_key": fmt.Sprintf("0x%x", keyPair.PublicKey),
			"created_at": keyPair.CreatedAt,
			"metadata":   keyPair.Metadata,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"keys":  keys,
		"total": len(keys),
	})
}

// GetKey gets details for a specific key
func (h *Handlers) GetKey(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	keyID := r.URL.Query().Get("key_id")
	if keyID == "" {
		http.Error(w, "key_id query parameter is required", http.StatusBadRequest)
		return
	}

	enclave := h.kernel.GetEnclave()
	keyPair, err := enclave.GetKeyPair(keyID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Key not found: %v", err), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"key_id":     keyPair.ID,
		"public_key": fmt.Sprintf("0x%x", keyPair.PublicKey),
		"created_at": keyPair.CreatedAt,
		"metadata":   keyPair.Metadata,
	})
}

// DeleteKey deletes a key from the keystore
func (h *Handlers) DeleteKey(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		KeyID string `json:"key_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	if req.KeyID == "" {
		http.Error(w, "key_id is required", http.StatusBadRequest)
		return
	}

	enclave := h.kernel.GetEnclave()
	if err := enclave.DeleteKeyPair(req.KeyID); err != nil {
		http.Error(w, fmt.Sprintf("Failed to delete key: %v", err), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"deleted": true,
		"key_id":  req.KeyID,
	})
}

// decodePrivateKey decodes a private key from hex or base64 format
// Supports:
// - Hex format: "0x..." or "..." (128 hex chars = 64 bytes)
// - Base64 format: "..." (base64 encoded 64 bytes)
func decodePrivateKey(keyStr string) ([]byte, error) {
	// Remove 0x prefix if present
	if len(keyStr) >= 2 && keyStr[0:2] == "0x" {
		keyStr = keyStr[2:]
	}

	// Try hex decoding first (64 bytes = 128 hex characters)
	if len(keyStr) == 128 {
		keyBytes, err := hex.DecodeString(keyStr)
		if err == nil && len(keyBytes) == 64 {
			return keyBytes, nil
		}
	}

	// Try base64 decoding
	keyBytes, err := base64.StdEncoding.DecodeString(keyStr)
	if err == nil && len(keyBytes) == 64 {
		return keyBytes, nil
	}

	// Try base64 URL encoding
	keyBytes, err = base64.URLEncoding.DecodeString(keyStr)
	if err == nil && len(keyBytes) == 64 {
		return keyBytes, nil
	}

	return nil, fmt.Errorf("invalid private key format: expected 64 bytes (128 hex chars with/without 0x prefix, or base64)")
}
