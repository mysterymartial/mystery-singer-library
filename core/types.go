package core

import (
	"encoding/json"
	"time"
)

// Plugin interface for microkernel architecture
type Plugin interface {
	Name() string
	Version() string
	Initialize(config map[string]interface{}) error
	Shutdown() error
	HandleMethod(method string, params json.RawMessage) (json.RawMessage, error)
}

// Transaction represents a generic transaction
type Transaction struct {
	ID        string                 `json:"id"`
	Chain     string                 `json:"chain"`
	Type      string                 `json:"type"`
	Data      map[string]interface{} `json:"data"`
	Timestamp time.Time              `json:"timestamp"`
}

// SignedTransaction represents a signed transaction
type SignedTransaction struct {
	Transaction Transaction `json:"transaction"`
	Signature   string      `json:"signature"`
	PublicKey   string      `json:"public_key"`
	Timestamp   time.Time   `json:"timestamp"`
}

// KeyPair represents a cryptographic key pair
type KeyPair struct {
	ID        string    `json:"id"`
	PublicKey []byte    `json:"public_key"`
	CreatedAt time.Time `json:"created_at"`
	Metadata  map[string]string `json:"metadata"`
}

// StorageBlob represents a blob stored on decentralized storage
type StorageBlob struct {
	CID         string                 `json:"cid"`
	Data        []byte                 `json:"data"`
	ContentType string                 `json:"content_type"`
	Metadata    map[string]interface{} `json:"metadata"`
	Timestamp   time.Time              `json:"timestamp"`
}

// Attestation represents a Seal attestation
type Attestation struct {
	ID        string                 `json:"id"`
	Data      []byte                 `json:"data"`
	Metadata  map[string]interface{} `json:"metadata"`
	Signature string                 `json:"signature"`
	Timestamp time.Time              `json:"timestamp"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// JSONRPCRequest represents a JSON-RPC 2.0 request
type JSONRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// JSONRPCResponse represents a JSON-RPC 2.0 response
type JSONRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *ErrorResponse  `json:"error,omitempty"`
}

// Metrics represents performance metrics
type Metrics struct {
	TransactionsTotal    int64         `json:"transactions_total"`
	TransactionDuration  time.Duration `json:"transaction_duration"`
	ErrorsTotal          int64         `json:"errors_total"`
	RateLimitHits        int64         `json:"rate_limit_hits"`
	KeystoreOperations   int64         `json:"keystore_operations"`
}










