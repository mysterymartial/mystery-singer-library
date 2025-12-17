package comm

import (
	"encoding/json"
	"fmt"
)

// JSONRPC implements JSON-RPC 2.0 protocol
type JSONRPC struct {
	handlers map[string]func(json.RawMessage) (json.RawMessage, error)
}

// NewJSONRPC creates a new JSON-RPC handler
func NewJSONRPC() *JSONRPC {
	return &JSONRPC{
		handlers: make(map[string]func(json.RawMessage) (json.RawMessage, error)),
	}
}

// RegisterMethod registers a JSON-RPC method handler
func (j *JSONRPC) RegisterMethod(method string, handler func(json.RawMessage) (json.RawMessage, error)) {
	j.handlers[method] = handler
}

// HandleRequest handles a JSON-RPC request
func (j *JSONRPC) HandleRequest(data []byte) ([]byte, error) {
	var req struct {
		JSONRPC string          `json:"jsonrpc"`
		ID      interface{}     `json:"id"`
		Method  string          `json:"method"`
		Params  json.RawMessage `json:"params,omitempty"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		return j.errorResponse(nil, -32700, "Parse error", err.Error())
	}

	if req.JSONRPC != "2.0" {
		return j.errorResponse(req.ID, -32600, "Invalid Request", "jsonrpc must be 2.0")
	}

	handler, exists := j.handlers[req.Method]
	if !exists {
		return j.errorResponse(req.ID, -32601, "Method not found", fmt.Sprintf("method %s not found", req.Method))
	}

	result, err := handler(req.Params)
	if err != nil {
		return j.errorResponse(req.ID, -32603, "Internal error", err.Error())
	}

	return j.successResponse(req.ID, result)
}

// successResponse creates a success response
func (j *JSONRPC) successResponse(id interface{}, result json.RawMessage) ([]byte, error) {
	resp := struct {
		JSONRPC string          `json:"jsonrpc"`
		ID      interface{}     `json:"id"`
		Result  json.RawMessage `json:"result"`
	}{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
	}

	return json.Marshal(resp)
}

// errorResponse creates an error response
func (j *JSONRPC) errorResponse(id interface{}, code int, message string, data interface{}) ([]byte, error) {
	resp := struct {
		JSONRPC string `json:"jsonrpc"`
		ID      interface{} `json:"id,omitempty"`
		Error   struct {
			Code    int         `json:"code"`
			Message string      `json:"message"`
			Data    interface{} `json:"data,omitempty"`
		} `json:"error"`
	}{
		JSONRPC: "2.0",
		ID:      id,
	}

	resp.Error.Code = code
	resp.Error.Message = message
	resp.Error.Data = data

	return json.Marshal(resp)
}










