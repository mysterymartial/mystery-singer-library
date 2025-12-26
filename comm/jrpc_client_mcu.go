//go:build tinygo
// +build tinygo

package comm

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// JRPCClient is a stub JSON-RPC client for TinyGo builds.
// Many MCU targets do not support net/http; networked RPC calls should be done off-device
// or via a platform-specific transport.
type JRPCClient struct {
	urls []string
}

func NewJRPCClient(url string) *JRPCClient {
	return &JRPCClient{urls: []string{url}}
}

func (c *JRPCClient) WithHTTPTimeout(d time.Duration) *JRPCClient { return c }

func (c *JRPCClient) Call(method string, params interface{}) (json.RawMessage, error) {
	return c.CallWithContext(context.Background(), method, params)
}

func (c *JRPCClient) CallWithContext(ctx context.Context, method string, params interface{}) (json.RawMessage, error) {
	return nil, fmt.Errorf("json-rpc client not supported on tinygo builds (method=%s)", method)
}





