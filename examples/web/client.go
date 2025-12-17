package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Client represents the signer client
type Client struct {
	baseURL string
	token   string
	client  *http.Client
}

// NewClient creates a new client
func NewClient(baseURL, token string) *Client {
	return &Client{
		baseURL: baseURL,
		token:   token,
		client:  &http.Client{},
	}
}

// SignSuiTransaction signs a Sui transaction
func (c *Client) SignSuiTransaction(tx map[string]interface{}, keyID string) (string, error) {
	req := map[string]interface{}{
		"transaction": tx,
		"key_id":      keyID,
	}

	var result struct {
		Signature string `json:"signature"`
	}

	if err := c.post("/api/v1/sui/sign", req, &result); err != nil {
		return "", err
	}

	return result.Signature, nil
}

// StoreWalrus stores data on Walrus
func (c *Client) StoreWalrus(data []byte, keyID string) (string, error) {
	req := map[string]interface{}{
		"data":         encodeBase64(data),
		"content_type": "application/octet-stream",
		"key_id":       keyID,
	}

	var result struct {
		CID string `json:"cid"`
	}

	if err := c.post("/api/v1/walrus/store", req, &result); err != nil {
		return "", err
	}

	return result.CID, nil
}

// Sign0GTransaction signs a 0G transaction
func (c *Client) Sign0GTransaction(tx map[string]interface{}, keyID string) (string, error) {
	req := map[string]interface{}{
		"transaction": tx,
		"key_id":      keyID,
	}

	var result struct {
		Signature string `json:"signature"`
	}

	if err := c.post("/api/v1/0g/sign", req, &result); err != nil {
		return "", err
	}

	return result.Signature, nil
}

// Store0G stores a blob on 0G DA
func (c *Client) Store0G(blob []byte, metadata map[string]interface{}, keyID string) (string, error) {
	req := map[string]interface{}{
		"blob":        encodeBase64(blob),
		"ai_metadata": metadata,
		"key_id":      keyID,
	}

	var result struct {
		CID string `json:"cid"`
	}

	if err := c.post("/api/v1/0g/store", req, &result); err != nil {
		return "", err
	}

	return result.CID, nil
}

// post makes a POST request
func (c *Client) post(path string, body interface{}, result interface{}) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", c.baseURL+path, bytes.NewReader(data))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("request failed: %d %s", resp.StatusCode, string(body))
	}

	return json.NewDecoder(resp.Body).Decode(result)
}

// Helper functions
func encodeBase64(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
}



