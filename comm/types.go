package comm

import (
	"encoding/json"
	"time"
)

// Transport interface for different communication methods
type Transport interface {
	Start() error
	Stop() error
	Send(data []byte) error
	Receive() ([]byte, error)
	IsConnected() bool
}

// Message represents a communication message
type Message struct {
	ID        string          `json:"id"`
	Type      string          `json:"type"`
	Data      json.RawMessage `json:"data"`
	Timestamp time.Time       `json:"timestamp"`
}

// Request represents a request message
type Request struct {
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
	ID     interface{}     `json:"id"`
}

// Response represents a response message
type Response struct {
	Result json.RawMessage `json:"result,omitempty"`
	Error  *Error          `json:"error,omitempty"`
	ID     interface{}     `json:"id"`
}

// Error represents an error response
type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}










