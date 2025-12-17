//go:build !tinygo
// +build !tinygo

package core

import (
	"encoding/binary"
	"errors"
	"fmt"
	_ "os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/karalabe/hid"
)

const (
	// Ledger vendor IDs (industry standard)
	ledgerVendorID1 = 0x2c97 // Ledger SAS
	ledgerVendorID2 = 0x2581 // Ledger (older devices)

	// APDU protocol constants (industry standard)
	apduHeaderSize   = 5
	apduMaxDataSize  = 255
	apduMaxChunkSize = 64 // HID packet size

	// Ledger APDU instruction codes (industry standard)
	insGetPublicKey = 0x02
	insSign         = 0x04
	insGetAppName   = 0x06
	insGetVersion   = 0x00

	// Ledger protocol version (pinned for security)
	ledgerProtocolVersion = 1

	// Rate limiting
	maxRequestsPerMinute = 10
	rateLimitWindow      = 1 * time.Minute
)

var (
	// ErrDeviceNotFound is returned when no Ledger device is found
	ErrDeviceNotFound = errors.New("Ledger device not found")

	// ErrDeviceBusy is returned when device is busy
	ErrDeviceBusy = errors.New("Ledger device is busy")

	// ErrUserRejected is returned when user rejects transaction on device
	ErrUserRejected = errors.New("transaction rejected by user on device")

	// ErrInvalidResponse is returned when device response is invalid
	ErrInvalidResponse = errors.New("invalid response from Ledger device")

	// ErrProtocolVersionMismatch is returned when protocol version doesn't match
	ErrProtocolVersionMismatch = errors.New("Ledger protocol version mismatch")

	// ErrRateLimitExceeded is returned when rate limit is exceeded
	ErrRateLimitExceeded = errors.New("rate limit exceeded for hardware wallet operations")
)

// LedgerSigner implements ExternalSigner for Ledger hardware wallets
// Production-ready implementation with APDU protocol, device enumeration, and security features
type LedgerSigner struct {
	device     *hid.Device
	devicePath string
	connected  bool
	mu         sync.RWMutex

	// Rate limiting
	requestTimes []time.Time
	rateLimitMu  sync.Mutex

	// Security features
	protocolVersion int
	lastError       error
}

// NewLedgerSigner creates a new Ledger signer instance
func NewLedgerSigner() (*LedgerSigner, error) {
	if !ExternalSigningEnabled() {
		return nil, ErrExternalSigningDisabled
	}

	signer := &LedgerSigner{
		connected:       false,
		protocolVersion: ledgerProtocolVersion,
		requestTimes:    make([]time.Time, 0),
	}

	// Attempt to connect to Ledger device
	if err := signer.connect(); err != nil {
		// Log but don't fail - device might not be connected yet
		Info("Ledger device not found", map[string]interface{}{
			"error": err.Error(),
		})
	}

	return signer, nil
}

// Name returns the signer name
func (l *LedgerSigner) Name() string {
	return "ledger"
}

// GetPublicKey retrieves the public key for a derivation path
// Path format: "m/44'/coin'/account'/change/address" (BIP44)
func (l *LedgerSigner) GetPublicKey(path string) ([]byte, error) {
	if !ExternalSigningEnabled() {
		return nil, ErrExternalSigningDisabled
	}

	// Check rate limit
	if err := l.checkRateLimit(); err != nil {
		return nil, err
	}

	l.mu.RLock()
	defer l.mu.RUnlock()

	if !l.connected {
		// Try to reconnect
		l.mu.RUnlock()
		if err := l.connect(); err != nil {
			return nil, ErrDeviceNotConnected
		}
		l.mu.RLock()
	}

	// Parse derivation path
	pathBytes, err := parseDerivationPath(path)
	if err != nil {
		return nil, fmt.Errorf("invalid derivation path: %w", err)
	}

	// Build APDU command: GET_PUBLIC_KEY
	// CLA: 0x80 (Ledger standard)
	// INS: 0x02 (GET_PUBLIC_KEY)
	// P1: 0x00 (show on device: false)
	// P2: 0x00 (unused)
	// Data: derivation path
	apdu := buildAPDU(0x80, insGetPublicKey, 0x00, 0x00, pathBytes)

	// Send APDU and receive response
	response, err := l.exchangeAPDU(apdu)
	if err != nil {
		l.lastError = err
		Error("Failed to get public key from Ledger", map[string]interface{}{
			"error": err.Error(),
			"path":  path,
		})
		return nil, fmt.Errorf("failed to get public key: %w", err)
	}

	// Parse response: public key is first 32 bytes
	if len(response) < 32 {
		return nil, ErrInvalidResponse
	}

	publicKey := response[:32]

	Info("Public key retrieved from Ledger", map[string]interface{}{
		"path":       path,
		"key_length": len(publicKey),
	})

	return publicKey, nil
}

// Sign signs a message using the key at the specified derivation path
// chain parameter is used to determine chain-specific APDU format
func (l *LedgerSigner) Sign(path string, message []byte) ([]byte, error) {
	return l.SignWithChain("", path, message)
}

// SignWithChain signs a message for a specific chain (uses chain-specific APDU)
func (l *LedgerSigner) SignWithChain(chain, path string, message []byte) ([]byte, error) {
	if !ExternalSigningEnabled() {
		return nil, ErrExternalSigningDisabled
	}

	// Check rate limit
	if err := l.checkRateLimit(); err != nil {
		return nil, err
	}

	l.mu.RLock()
	defer l.mu.RUnlock()

	if !l.connected {
		// Try to reconnect
		l.mu.RUnlock()
		if err := l.connect(); err != nil {
			return nil, ErrDeviceNotConnected
		}
		l.mu.RLock()
	}

	// Parse derivation path
	pathBytes, err := parseDerivationPath(path)
	if err != nil {
		return nil, fmt.Errorf("invalid derivation path: %w", err)
	}

	// Build chain-specific APDU command
	var apdu []byte
	if chain != "" {
		apdu, err = BuildSignAPDUForChain(chain, pathBytes, message)
		if err != nil {
			return nil, fmt.Errorf("failed to build APDU for chain %s: %w", chain, err)
		}
	} else {
		// Default to Ed25519 (Sui/0G/Seal/Walrus)
		data := append(pathBytes, message...)
		apdu = buildAPDU(0x80, insSign, 0x01, 0x00, data)
	}

	// Send APDU and receive response
	// This will display transaction on device screen for user approval
	response, err := l.exchangeAPDU(apdu)
	if err != nil {
		// Check if user rejected
		if strings.Contains(err.Error(), "0x6985") || strings.Contains(err.Error(), "denied") {
			l.lastError = ErrUserRejected
			return nil, ErrUserRejected
		}

		l.lastError = err
		Error("Failed to sign with Ledger", map[string]interface{}{
			"error": err.Error(),
			"path":  path,
			"chain": chain,
		})
		return nil, fmt.Errorf("failed to sign: %w", err)
	}

	// Parse response: signature length depends on chain
	sigLength := 64 // Ed25519 default
	if chain == "xdc" {
		sigLength = 65 // ECDSA (r, s, v)
	}

	if len(response) < sigLength {
		return nil, ErrInvalidResponse
	}

	signature := response[:sigLength]

	Info("Transaction signed with Ledger", map[string]interface{}{
		"path":         path,
		"chain":        chain,
		"sig_length":   len(signature),
		"message_size": len(message),
	})

	return signature, nil
}

// Close closes the connection to the hardware wallet
func (l *LedgerSigner) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if !l.connected || l.device == nil {
		return nil
	}

	if err := l.device.Close(); err != nil {
		Error("Failed to close Ledger device", map[string]interface{}{
			"error": err.Error(),
		})
		return err
	}

	l.connected = false
	l.device = nil

	Info("Ledger device closed")
	return nil
}

// IsConnected checks if the hardware wallet is connected
func (l *LedgerSigner) IsConnected() bool {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.connected
}

// connect attempts to connect to a Ledger device
func (l *LedgerSigner) connect() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.connected && l.device != nil {
		return nil
	}

	// Enumerate USB HID devices
	devices := hid.Enumerate(ledgerVendorID1, 0x0000)
	if len(devices) == 0 {
		// Try alternative vendor ID
		devices = hid.Enumerate(ledgerVendorID2, 0x0000)
	}

	if len(devices) == 0 {
		return ErrDeviceNotFound
	}

	// Use first available Ledger device
	device := devices[0]

	// Open device
	ledgerDevice, err := device.Open()
	if err != nil {
		return fmt.Errorf("failed to open Ledger device: %w", err)
	}

	// Verify protocol version
	if err := l.verifyProtocolVersion(ledgerDevice); err != nil {
		ledgerDevice.Close()
		return err
	}

	l.device = ledgerDevice
	l.devicePath = device.Path
	l.connected = true
	l.lastError = nil

	Info("Ledger device connected", map[string]interface{}{
		"path":    device.Path,
		"product": device.Product,
		"vendor":  fmt.Sprintf("0x%04x", device.VendorID),
	})

	return nil
}

// verifyProtocolVersion verifies the Ledger protocol version
func (l *LedgerSigner) verifyProtocolVersion(device *hid.Device) error {
	// Build APDU: GET_VERSION
	apdu := buildAPDU(0x80, insGetVersion, 0x00, 0x00, nil)

	response, err := l.exchangeAPDUWithDevice(device, apdu)
	if err != nil {
		return fmt.Errorf("failed to get protocol version: %w", err)
	}

	// Parse version from response
	if len(response) < 1 {
		return ErrInvalidResponse
	}

	version := int(response[0])
	if version != l.protocolVersion {
		return fmt.Errorf("%w: expected %d, got %d", ErrProtocolVersionMismatch, l.protocolVersion, version)
	}

	return nil
}

// exchangeAPDU sends an APDU command and receives response
func (l *LedgerSigner) exchangeAPDU(apdu []byte) ([]byte, error) {
	if l.device == nil {
		return nil, ErrDeviceNotConnected
	}

	return l.exchangeAPDUWithDevice(l.device, apdu)
}

// exchangeAPDUWithDevice sends an APDU command to a specific device
func (l *LedgerSigner) exchangeAPDUWithDevice(device *hid.Device, apdu []byte) ([]byte, error) {
	// Send APDU in chunks (HID packet size is 64 bytes)
	// First packet: channel (2 bytes) + APDU header (5 bytes) + data (up to 57 bytes)
	// Subsequent packets: channel (2 bytes) + data (up to 62 bytes)

	channel := []byte{0x01, 0x01} // Default channel

	// Send first packet
	firstChunkSize := apduMaxChunkSize - len(channel) - apduHeaderSize
	if firstChunkSize > len(apdu) {
		firstChunkSize = len(apdu)
	}

	firstPacket := append(channel, apdu[:firstChunkSize]...)
	// Pad to 64 bytes
	for len(firstPacket) < apduMaxChunkSize {
		firstPacket = append(firstPacket, 0x00)
	}

	if _, err := device.Write(firstPacket); err != nil {
		return nil, fmt.Errorf("failed to write to device: %w", err)
	}

	// Send remaining chunks if needed
	offset := firstChunkSize
	for offset < len(apdu) {
		chunkSize := apduMaxChunkSize - len(channel)
		if chunkSize > len(apdu)-offset {
			chunkSize = len(apdu) - offset
		}

		chunk := append(channel, apdu[offset:offset+chunkSize]...)
		// Pad to 64 bytes
		for len(chunk) < apduMaxChunkSize {
			chunk = append(chunk, 0x00)
		}

		if _, err := device.Write(chunk); err != nil {
			return nil, fmt.Errorf("failed to write chunk to device: %w", err)
		}

		offset += chunkSize
	}

	// Read response
	response := make([]byte, 0, 1024)
	buffer := make([]byte, apduMaxChunkSize)

	for {
		n, err := device.Read(buffer)
		if err != nil {
			return nil, fmt.Errorf("failed to read from device: %w", err)
		}

		if n == 0 {
			break
		}

		// Skip channel bytes (first 2 bytes)
		if len(buffer) >= 2 {
			response = append(response, buffer[2:n]...)
		}

		// Check if this is the last packet (SW1/SW2 status words)
		if n < apduMaxChunkSize {
			break
		}
	}

	// Parse response
	if len(response) < 2 {
		return nil, ErrInvalidResponse
	}

	// Extract status words (last 2 bytes)
	sw1 := response[len(response)-2]
	sw2 := response[len(response)-1]
	data := response[:len(response)-2]

	// Check status
	if sw1 != 0x90 || sw2 != 0x00 {
		// Error status
		statusCode := fmt.Sprintf("0x%02x%02x", sw1, sw2)

		// Map common error codes
		switch statusCode {
		case "0x6985":
			return nil, ErrUserRejected
		case "0x6a80":
			return nil, fmt.Errorf("invalid data: %s", statusCode)
		case "0x6a82":
			return nil, fmt.Errorf("file not found: %s", statusCode)
		case "0x6d00":
			return nil, fmt.Errorf("instruction not supported: %s", statusCode)
		default:
			return nil, fmt.Errorf("device error: %s", statusCode)
		}
	}

	return data, nil
}

// checkRateLimit checks if rate limit is exceeded
func (l *LedgerSigner) checkRateLimit() error {
	l.rateLimitMu.Lock()
	defer l.rateLimitMu.Unlock()

	now := time.Now()

	// Remove old requests outside the window
	validTimes := make([]time.Time, 0)
	for _, t := range l.requestTimes {
		if now.Sub(t) < rateLimitWindow {
			validTimes = append(validTimes, t)
		}
	}
	l.requestTimes = validTimes

	// Check if limit exceeded
	if len(l.requestTimes) >= maxRequestsPerMinute {
		return ErrRateLimitExceeded
	}

	// Record this request
	l.requestTimes = append(l.requestTimes, now)

	return nil
}

// buildAPDU builds an APDU command
// APDU format: CLA INS P1 P2 [LC] [Data] [LE]
func buildAPDU(cla, ins, p1, p2 byte, data []byte) []byte {
	apdu := make([]byte, 0, apduHeaderSize+len(data)+1)

	// Header
	apdu = append(apdu, cla, ins, p1, p2)

	// Data length
	if len(data) > 0 {
		apdu = append(apdu, byte(len(data)))
		apdu = append(apdu, data...)
	} else {
		apdu = append(apdu, 0x00)
	}

	return apdu
}

// parseDerivationPath parses a BIP44 derivation path into bytes
// Format: "m/44'/coin'/account'/change/address"
func parseDerivationPath(path string) ([]byte, error) {
	// Remove "m/" prefix
	path = strings.TrimPrefix(path, "m/")

	// Split by "/"
	parts := strings.Split(path, "/")
	if len(parts) < 5 {
		return nil, fmt.Errorf("invalid derivation path format")
	}

	// Parse each part
	indices := make([]uint32, 0, len(parts))
	for _, part := range parts {
		// Remove "'" suffix if present (hardened)
		hardened := strings.HasSuffix(part, "'")
		part = strings.TrimSuffix(part, "'")

		// Parse number
		index, err := strconv.ParseUint(part, 10, 32)
		if err != nil {
			return nil, fmt.Errorf("invalid path component: %s", part)
		}

		// Add hardened flag
		if hardened {
			index |= 0x80000000
		}

		indices = append(indices, uint32(index))
	}

	// Convert to bytes (each index is 4 bytes, big-endian)
	result := make([]byte, 0, len(indices)*4+1)
	result = append(result, byte(len(indices))) // Path length

	for _, index := range indices {
		indexBytes := make([]byte, 4)
		binary.BigEndian.PutUint32(indexBytes, index)
		result = append(result, indexBytes...)
	}

	return result, nil
}

// initLedgerSigner initializes the Ledger signer if enabled
func initLedgerSigner() {
	if !ExternalSigningEnabled() {
		return
	}

	signer, err := NewLedgerSigner()
	if err != nil {
		// Log but don't fail - hardware wallet is optional
		Info("Ledger signer initialization skipped", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}

	if err := RegisterExternalSigner(signer); err != nil {
		Error("Failed to register Ledger signer", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}

	Info("Ledger signer registered successfully")
}

func init() {
	// Initialize Ledger signer on package load (if enabled)
	initLedgerSigner()
}
