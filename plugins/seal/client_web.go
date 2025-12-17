//go:build !tinygo
// +build !tinygo

package seal

import (
	_ "encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/comm"
)

// initClient initializes Seal client for web/desktop builds using JRPC
func (p *Plugin) initClient(rpcURL string) error {
	// For web/desktop builds, use JRPC client for Seal communication
	// Seal uses Sui network, so we use JRPC to communicate with Sui (same as Sui plugin)
	jrpcClient := comm.NewJRPCClient(rpcURL)
	p.sealClient = jrpcClient
	return nil
}

// verifyAttestationImpl verifies a Seal attestation using JRPC (web/desktop)
func (p *Plugin) verifyAttestationImpl(id, signature, data string) (bool, error) {
	if p.sealClient == nil {
		return false, fmt.Errorf("JRPC client not initialized")
	}
	jrpcClient, ok := p.sealClient.(*comm.JRPCClient)
	if !ok || jrpcClient == nil {
		return false, fmt.Errorf("JRPC client not initialized")
	}

	// Build JRPC params for Seal verification
	params := map[string]interface{}{
		"id":        id,
		"signature": signature,
		"data":      data,
	}

	// Call Seal verification via JRPC (using Sui network)
	result, err := jrpcClient.Call("seal_verifyAttestation", params)
	if err != nil {
		return false, fmt.Errorf("failed to verify attestation via JRPC: %w", err)
	}

	// Parse result
	var verifyResult struct {
		Valid bool `json:"valid"`
	}

	if err := json.Unmarshal(result, &verifyResult); err != nil {
		return false, fmt.Errorf("failed to unmarshal verify result: %w", err)
	}

	return verifyResult.Valid, nil
}

// queryAttestationsImpl queries attestations using JRPC (web/desktop)
func (p *Plugin) queryAttestationsImpl(query map[string]interface{}, limit, offset int) ([]map[string]interface{}, error) {
	if p.sealClient == nil {
		return nil, fmt.Errorf("JRPC client not initialized")
	}
	jrpcClient, ok := p.sealClient.(*comm.JRPCClient)
	if !ok || jrpcClient == nil {
		return nil, fmt.Errorf("JRPC client not initialized")
	}

	params := map[string]interface{}{
		"query":  query,
		"limit":  limit,
		"offset": offset,
	}

	result, err := jrpcClient.Call("seal_queryAttestations", params)
	if err != nil {
		return nil, fmt.Errorf("failed to query attestations via JRPC: %w", err)
	}

	var queryResult struct {
		Items []map[string]interface{} `json:"items"`
	}

	if err := json.Unmarshal(result, &queryResult); err != nil {
		return nil, fmt.Errorf("failed to unmarshal query result: %w", err)
	}

	return queryResult.Items, nil
}

// revokeAttestationImpl revokes an attestation using JRPC (web/desktop)
func (p *Plugin) revokeAttestationImpl(id, keyID string) (bool, error) {
	if p.sealClient == nil {
		return false, fmt.Errorf("JRPC client not initialized")
	}
	jrpcClient, ok := p.sealClient.(*comm.JRPCClient)
	if !ok || jrpcClient == nil {
		return false, fmt.Errorf("JRPC client not initialized")
	}

	params := map[string]interface{}{
		"id":     id,
		"key_id": keyID,
	}

	result, err := jrpcClient.Call("seal_revokeAttestation", params)
	if err != nil {
		return false, fmt.Errorf("failed to revoke attestation via JRPC: %w", err)
	}

	var revokeResult struct {
		Revoked bool `json:"revoked"`
	}

	if err := json.Unmarshal(result, &revokeResult); err != nil {
		return false, fmt.Errorf("failed to unmarshal revoke result: %w", err)
	}

	return revokeResult.Revoked, nil
}

// getAttestationHistoryImpl gets attestation history using JRPC (web/desktop)
func (p *Plugin) getAttestationHistoryImpl(keyID string, limit, offset int) ([]map[string]interface{}, error) {
	if p.sealClient == nil {
		return nil, fmt.Errorf("JRPC client not initialized")
	}
	jrpcClient, ok := p.sealClient.(*comm.JRPCClient)
	if !ok || jrpcClient == nil {
		return nil, fmt.Errorf("JRPC client not initialized")
	}

	params := map[string]interface{}{
		"key_id": keyID,
		"limit":  limit,
		"offset": offset,
	}

	result, err := jrpcClient.Call("seal_getAttestationHistory", params)
	if err != nil {
		return nil, fmt.Errorf("failed to get attestation history via JRPC: %w", err)
	}

	var historyResult struct {
		Items []map[string]interface{} `json:"items"`
	}

	if err := json.Unmarshal(result, &historyResult); err != nil {
		return nil, fmt.Errorf("failed to unmarshal history result: %w", err)
	}

	return historyResult.Items, nil
}

// batchOperationImpl executes batch operations on Seal using JRPC (web/desktop)
func (p *Plugin) batchOperationImpl(operation string, items []map[string]interface{}, keyID string) ([]map[string]interface{}, error) {
	if p.sealClient == nil {
		return nil, fmt.Errorf("JRPC client not initialized")
	}
	jrpcClient, ok := p.sealClient.(*comm.JRPCClient)
	if !ok || jrpcClient == nil {
		return nil, fmt.Errorf("JRPC client not initialized")
	}

	params := map[string]interface{}{
		"operation": operation,
		"items":     items,
		"key_id":    keyID,
	}

	result, err := jrpcClient.Call("seal_batchOperation", params)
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

// linkAttestationsImpl links related attestations using JRPC (web/desktop)
func (p *Plugin) linkAttestationsImpl(fromID, toID, keyID string) (bool, error) {
	if p.sealClient == nil {
		return false, fmt.Errorf("JRPC client not initialized")
	}
	jrpcClient, ok := p.sealClient.(*comm.JRPCClient)
	if !ok || jrpcClient == nil {
		return false, fmt.Errorf("JRPC client not initialized")
	}

	params := map[string]interface{}{
		"from_id": fromID,
		"to_id":   toID,
		"key_id":  keyID,
	}

	result, err := jrpcClient.Call("seal_linkAttestations", params)
	if err != nil {
		return false, fmt.Errorf("failed to link attestations via JRPC: %w", err)
	}

	var linkResult struct {
		Linked bool `json:"linked"`
	}

	if err := json.Unmarshal(result, &linkResult); err != nil {
		return false, fmt.Errorf("failed to unmarshal link result: %w", err)
	}

	return linkResult.Linked, nil
}
