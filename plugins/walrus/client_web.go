//go:build !tinygo
// +build !tinygo

package walrus

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/comm"
	"github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
)

// initClient initializes Walrus client for web/desktop builds using JRPC
func (p *Plugin) initClient(rpcURL string) error {
	// For web/desktop builds, use JRPC client for Walrus communication
	// Walrus uses Sui network, so we use JRPC to communicate with Sui (same as Sui plugin)
	jrpcClient := comm.NewJRPCClient(rpcURL)
	p.walrusClient = jrpcClient
	return nil
}

// storeBlobImpl stores a blob on Walrus using JRPC (web/desktop)
func (p *Plugin) storeBlobImpl(data []byte, contentType string, keyID string) (string, error) {
	if p.walrusClient == nil {
		return "", fmt.Errorf("JRPC client not initialized")
	}
	jrpcClient, ok := p.walrusClient.(*comm.JRPCClient)
	if !ok || jrpcClient == nil {
		return "", fmt.Errorf("JRPC client not initialized")
	}
	if jrpcClient == nil {
		return "", fmt.Errorf("JRPC client not initialized")
	}

	// Encode data as base64 for JSON-RPC
	dataBase64 := base64.StdEncoding.EncodeToString(data)

	// Build JRPC params for Walrus storage
	params := map[string]interface{}{
		"data":         dataBase64,
		"content_type": contentType,
	}

	// Call Walrus storage via JRPC (using Sui network)
	result, err := jrpcClient.Call("walrus_storeBlob", params)
	if err != nil {
		return "", fmt.Errorf("failed to store blob via JRPC: %w", err)
	}

	// Parse result
	var storeResult struct {
		CID string `json:"cid"`
	}

	if err := json.Unmarshal(result, &storeResult); err != nil {
		return "", fmt.Errorf("failed to unmarshal store result: %w", err)
	}

	return storeResult.CID, nil
}

// retrieveBlobImpl retrieves a blob from Walrus using JRPC (web/desktop)
func (p *Plugin) retrieveBlobImpl(cid string) (*core.StorageBlob, error) {
	if p.walrusClient == nil {
		return nil, fmt.Errorf("JRPC client not initialized")
	}
	jrpcClient, ok := p.walrusClient.(*comm.JRPCClient)
	if !ok || jrpcClient == nil {
		return nil, fmt.Errorf("JRPC client not initialized")
	}

	// Build JRPC params for Walrus retrieval
	params := map[string]interface{}{
		"cid": cid,
	}

	// Call Walrus retrieval via JRPC (using Sui network)
	result, err := jrpcClient.Call("walrus_retrieveBlob", params)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve blob via JRPC: %w", err)
	}

	// Parse result
	var retrieveResult struct {
		Data        string `json:"data"`
		ContentType string `json:"content_type"`
	}

	if err := json.Unmarshal(result, &retrieveResult); err != nil {
		return nil, fmt.Errorf("failed to unmarshal retrieve result: %w", err)
	}

	// Decode base64 data
	data, err := base64.StdEncoding.DecodeString(retrieveResult.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to decode blob data: %w", err)
	}

	return &core.StorageBlob{
		CID:         cid,
		Data:        data,
		ContentType: retrieveResult.ContentType,
		Metadata:    make(map[string]interface{}),
		Timestamp:   time.Now(),
	}, nil
}

// queryBlobsImpl queries blobs on Walrus using JRPC (web/desktop)
func (p *Plugin) queryBlobsImpl(query map[string]interface{}, limit, offset int) ([]map[string]interface{}, error) {
	if p.walrusClient == nil {
		return nil, fmt.Errorf("JRPC client not initialized")
	}
	jrpcClient, ok := p.walrusClient.(*comm.JRPCClient)
	if !ok || jrpcClient == nil {
		return nil, fmt.Errorf("JRPC client not initialized")
	}

	params := map[string]interface{}{
		"query":  query,
		"limit":  limit,
		"offset": offset,
	}

	result, err := jrpcClient.Call("walrus_queryBlobs", params)
	if err != nil {
		return nil, fmt.Errorf("failed to query blobs via JRPC: %w", err)
	}

	var queryResult struct {
		Items []map[string]interface{} `json:"items"`
	}

	if err := json.Unmarshal(result, &queryResult); err != nil {
		return nil, fmt.Errorf("failed to unmarshal query result: %w", err)
	}

	return queryResult.Items, nil
}

// listBlobsImpl lists all stored blobs on Walrus using JRPC (web/desktop)
func (p *Plugin) listBlobsImpl(limit, offset int) ([]map[string]interface{}, error) {
	if p.walrusClient == nil {
		return nil, fmt.Errorf("JRPC client not initialized")
	}
	jrpcClient, ok := p.walrusClient.(*comm.JRPCClient)
	if !ok || jrpcClient == nil {
		return nil, fmt.Errorf("JRPC client not initialized")
	}

	params := map[string]interface{}{
		"limit":  limit,
		"offset": offset,
	}

	result, err := jrpcClient.Call("walrus_listBlobs", params)
	if err != nil {
		return nil, fmt.Errorf("failed to list blobs via JRPC: %w", err)
	}

	var listResult struct {
		Items []map[string]interface{} `json:"items"`
	}

	if err := json.Unmarshal(result, &listResult); err != nil {
		return nil, fmt.Errorf("failed to unmarshal list result: %w", err)
	}

	return listResult.Items, nil
}

// updateBlobMetadataImpl updates metadata for a stored blob using JRPC (web/desktop)
func (p *Plugin) updateBlobMetadataImpl(cid string, metadata map[string]interface{}, keyID string) (map[string]interface{}, error) {
	if p.walrusClient == nil {
		return nil, fmt.Errorf("JRPC client not initialized")
	}
	jrpcClient, ok := p.walrusClient.(*comm.JRPCClient)
	if !ok || jrpcClient == nil {
		return nil, fmt.Errorf("JRPC client not initialized")
	}

	params := map[string]interface{}{
		"cid":      cid,
		"metadata": metadata,
		"key_id":   keyID,
	}

	result, err := jrpcClient.Call("walrus_updateBlobMetadata", params)
	if err != nil {
		return nil, fmt.Errorf("failed to update blob metadata via JRPC: %w", err)
	}

	var updateResult struct {
		Metadata map[string]interface{} `json:"metadata"`
	}

	if err := json.Unmarshal(result, &updateResult); err != nil {
		return nil, fmt.Errorf("failed to unmarshal update result: %w", err)
	}

	return updateResult.Metadata, nil
}

// deleteBlobImpl deletes a blob from Walrus using JRPC (web/desktop)
func (p *Plugin) deleteBlobImpl(cid string, keyID string) (bool, error) {
	if p.walrusClient == nil {
		return false, fmt.Errorf("JRPC client not initialized")
	}
	jrpcClient, ok := p.walrusClient.(*comm.JRPCClient)
	if !ok || jrpcClient == nil {
		return false, fmt.Errorf("JRPC client not initialized")
	}

	params := map[string]interface{}{
		"cid":    cid,
		"key_id": keyID,
	}

	result, err := jrpcClient.Call("walrus_deleteBlob", params)
	if err != nil {
		return false, fmt.Errorf("failed to delete blob via JRPC: %w", err)
	}

	var deleteResult struct {
		Deleted bool `json:"deleted"`
	}

	if err := json.Unmarshal(result, &deleteResult); err != nil {
		return false, fmt.Errorf("failed to unmarshal delete result: %w", err)
	}

	return deleteResult.Deleted, nil
}

// batchOperationImpl executes batch operations on Walrus using JRPC (web/desktop)
func (p *Plugin) batchOperationImpl(operation string, items []map[string]interface{}, keyID string) ([]map[string]interface{}, error) {
	if p.walrusClient == nil {
		return nil, fmt.Errorf("JRPC client not initialized")
	}
	jrpcClient, ok := p.walrusClient.(*comm.JRPCClient)
	if !ok || jrpcClient == nil {
		return nil, fmt.Errorf("JRPC client not initialized")
	}

	params := map[string]interface{}{
		"operation": operation,
		"items":     items,
		"key_id":    keyID,
	}

	result, err := jrpcClient.Call("walrus_batchOperation", params)
	if err != nil {
		return nil, fmt.Errorf("failed to execute batch operation via JRPC: %w", err)
	}

	var batchResult struct {
		Results []map[string]interface{} `json:"results"`
	}

	if err := json.Unmarshal(result, &batchResult); err != nil {
		return nil, fmt.Errorf("failed to unmarshal batch result: %w", err)
	}

	return batchResult.Results, nil
}
