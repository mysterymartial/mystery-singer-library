//go:build !tinygo
// +build !tinygo

package comm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// JRPCClient is a JSON-RPC 2.0 client for making requests to external services
type JRPCClient struct {
	urls       []string
	httpClient *http.Client
}

// NewJRPCClient creates a new JSON-RPC client
func NewJRPCClient(url string) *JRPCClient {
	urls := parseRPCURLs(url)
	if len(urls) == 0 {
		// Keep behavior predictable: caller passed empty; still create client.
		urls = []string{}
	}
	return &JRPCClient{
		urls: urls,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// WithHTTPTimeout allows overriding client timeout.
func (c *JRPCClient) WithHTTPTimeout(d time.Duration) *JRPCClient {
	if d > 0 {
		c.httpClient.Timeout = d
	}
	return c
}

// Call makes a JSON-RPC 2.0 call to the remote server
func (c *JRPCClient) Call(method string, params interface{}) (json.RawMessage, error) {
	return c.CallWithContext(context.Background(), method, params)
}

// CallWithContext makes a JSON-RPC call honoring ctx, with retries and endpoint failover.
func (c *JRPCClient) CallWithContext(ctx context.Context, method string, params interface{}) (json.RawMessage, error) {
	// Build JSON-RPC request
	req := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  method,
		"params":  params,
	}

	// Marshal request
	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal JSON-RPC request: %w", err)
	}
	if len(c.urls) == 0 {
		return nil, fmt.Errorf("no JSON-RPC endpoint configured")
	}

	attempts := getEnvInt("JRPC_RETRIES", 2) + 1
	baseDelay := time.Duration(getEnvInt("JRPC_BACKOFF_MS", 200)) * time.Millisecond
	jitter := time.Duration(getEnvInt("JRPC_JITTER_MS", 100)) * time.Millisecond

	var lastErr error
	for a := 0; a < attempts; a++ {
		for _, url := range c.urls {
			res, err := c.callOnce(ctx, url, reqBody)
			if err == nil {
				return res, nil
			}
			lastErr = err
		}
		// backoff between attempts (except after final)
		if a < attempts-1 {
			sleep := baseDelay * time.Duration(1<<a)
			if jitter > 0 {
				sleep += time.Duration(rand.Int63n(int64(jitter)))
			}
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(sleep):
			}
		}
	}
	return nil, lastErr
}

func (c *JRPCClient) callOnce(ctx context.Context, url string, reqBody []byte) (json.RawMessage, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send JSON-RPC request: %w", err)
	}
	defer resp.Body.Close()

	// Parse JSON-RPC response
	var jsonrpcResp struct {
		JSONRPC string          `json:"jsonrpc"`
		ID      interface{}     `json:"id"`
		Result  json.RawMessage `json:"result,omitempty"`
		Error   *struct {
			Code    int         `json:"code"`
			Message string      `json:"message"`
			Data    interface{} `json:"data,omitempty"`
		} `json:"error,omitempty"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&jsonrpcResp); err != nil {
		return nil, fmt.Errorf("failed to decode JSON-RPC response: %w", err)
	}

	if jsonrpcResp.Error != nil {
		return nil, fmt.Errorf("JSON-RPC error: %s (code: %d)", jsonrpcResp.Error.Message, jsonrpcResp.Error.Code)
	}

	return jsonrpcResp.Result, nil
}

func parseRPCURLs(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	// Support comma-separated failover URLs in the same config field.
	parts := strings.Split(s, ",")
	var out []string
	for _, p := range parts {
		u := strings.TrimSpace(p)
		if u != "" {
			out = append(out, u)
		}
	}
	return out
}

func getEnvInt(key string, def int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}








