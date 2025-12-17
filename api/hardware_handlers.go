package api

import (
	_ "encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
)

// HardwareSignRequest represents a hardware wallet signing request
// Supports all chains: Sui, Walrus, Seal, 0G, XDC
type HardwareSignRequest struct {
	// Chain name: "sui", "walrus", "seal", "0g", "xdc"
	Chain string `json:"chain"`

	// Transaction data (chain-specific format)
	Transaction map[string]interface{} `json:"transaction"`

	// Derivation path (BIP44 format, e.g., "m/44'/784'/0'/0/0")
	// If empty, uses default path for chain
	DerivationPath string `json:"derivation_path,omitempty"`

	// Signer name (default: "ledger")
	SignerName string `json:"signer_name,omitempty"`
}

// HardwareSignResponse represents a hardware wallet signing response
type HardwareSignResponse struct {
	Signature string `json:"signature"`
	PublicKey string `json:"public_key"`
	Chain     string `json:"chain"`
}

// HardwareSign handles hardware wallet signing for all chains
// This endpoint allows MCU to call desktop signer via HTTP proxy
func (h *Handlers) HardwareSign(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req HardwareSignRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	// Validate chain
	if req.Chain == "" {
		http.Error(w, "chain is required", http.StatusBadRequest)
		return
	}

	// Validate chain is supported
	supportedChains := map[string]bool{
		"sui":    true,
		"walrus": true,
		"seal":   true,
		"0g":     true,
		"xdc":    true,
	}
	if !supportedChains[req.Chain] {
		http.Error(w, fmt.Sprintf("unsupported chain: %s", req.Chain), http.StatusBadRequest)
		return
	}

	// Get signer name (default: "ledger")
	signerName := req.SignerName
	if signerName == "" {
		signerName = "ledger"
	}

	// Get derivation path (default: chain-specific)
	derivationPath := req.DerivationPath
	if derivationPath == "" {
		derivationPath = core.GetDefaultDerivationPath(req.Chain)
	}

	// Serialize transaction for signing (chain-specific)
	txData, err := serializeTransactionForSigning(req.Chain, req.Transaction)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to serialize transaction: %v", err), http.StatusBadRequest)
		return
	}

	// Sign using external signer (hardware wallet) with chain-specific APDU
	signature, err := core.UseExternalSignerWithChain(signerName, req.Chain, derivationPath, txData)
	if err != nil {
		http.Error(w, fmt.Sprintf("Hardware wallet signing failed: %v", err), http.StatusInternalServerError)
		return
	}

	// Get public key from hardware wallet
	signer, err := core.GetExternalSigner(signerName)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get signer: %v", err), http.StatusInternalServerError)
		return
	}

	publicKey, err := signer.GetPublicKey(derivationPath)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get public key: %v", err), http.StatusInternalServerError)
		return
	}

	// Return response
	response := HardwareSignResponse{
		Signature: fmt.Sprintf("0x%x", signature),
		PublicKey: fmt.Sprintf("0x%x", publicKey),
		Chain:     req.Chain,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// serializeTransactionForSigning serializes transaction data for signing
// Chain-specific serialization following industry standards
func serializeTransactionForSigning(chain string, tx map[string]interface{}) ([]byte, error) {
	switch chain {
	case "sui":
		// Sui: JSON serialization (deterministic)
		return json.Marshal(tx)
	case "walrus":
		// Walrus: JSON serialization
		return json.Marshal(tx)
	case "seal":
		// Seal: JSON serialization
		return json.Marshal(tx)
	case "0g":
		// 0G: Deterministic JSON serialization (only transaction fields)
		// Extract only transaction data fields
		txData := make(map[string]interface{})
		if to, ok := tx["to"]; ok {
			txData["to"] = to
		}
		if value, ok := tx["value"]; ok {
			txData["value"] = value
		}
		if data, ok := tx["data"]; ok {
			txData["data"] = data
		}
		if nonce, ok := tx["nonce"]; ok {
			txData["nonce"] = nonce
		}
		if gasLimit, ok := tx["gas_limit"]; ok {
			txData["gas_limit"] = gasLimit
		}
		if gasPrice, ok := tx["gas_price"]; ok {
			txData["gas_price"] = gasPrice
		}
		return json.Marshal(txData)
	case "xdc":
		// XDC: RLP encoding (EIP-155 format)
		// For now, use JSON (full implementation would use RLP)
		return json.Marshal(tx)
	default:
		return nil, fmt.Errorf("unsupported chain: %s", chain)
	}
}
