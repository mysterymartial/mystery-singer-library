package core

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/crypto"
	"golang.org/x/crypto/pbkdf2"
)

func isSupportedChain(chain string) bool {
	switch strings.ToLower(chain) {
	case "sui", "0g", "seal", "walrus", "xdc", "solana", "ethereum":
		return true
	default:
		return false
	}
}

// SecureEnclave implements secure key storage using enclave pattern
type SecureEnclave struct {
	keystorePath string
	password     string
	keys         map[string]*KeyPair
	mu           sync.RWMutex
	encrypted    bool
}

// NewSecureEnclave creates a new secure enclave
func NewSecureEnclave(keystorePath, password string, encrypt bool) (*SecureEnclave, error) {
	enclave := &SecureEnclave{
		keystorePath: keystorePath,
		password:     password,
		keys:         make(map[string]*KeyPair),
		encrypted:    encrypt,
	}

	// Create keystore directory if it doesn't exist
	if err := os.MkdirAll(keystorePath, 0700); err != nil {
		return nil, fmt.Errorf("failed to create keystore directory: %w", err)
	}

	// Load existing keys
	if err := enclave.loadKeys(); err != nil {
		return nil, fmt.Errorf("failed to load keys: %w", err)
	}

	return enclave, nil
}

// GenerateKeyPair generates a new key pair (public key only stored, private key in memory)
func (e *SecureEnclave) GenerateKeyPair(id string, metadata map[string]string) (*KeyPair, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if _, exists := e.keys[id]; exists {
		return nil, fmt.Errorf("key %s already exists", id)
	}

	// Generate Ed25519 key pair using crypto layer
	cryptoKeyPair, err := crypto.GenerateKeyPair()
	if err != nil {
		return nil, fmt.Errorf("failed to generate key pair: %w", err)
	}

	keyPair := &KeyPair{
		ID:        id,
		PublicKey: cryptoKeyPair.PublicKey,
		CreatedAt: time.Now(),
		Metadata:  metadata,
	}

	e.keys[id] = keyPair

	// Save private key to encrypted storage
	if err := e.savePrivateKey(id, cryptoKeyPair.PrivateKey); err != nil {
		delete(e.keys, id)
		return nil, fmt.Errorf("failed to save private key: %w", err)
	}

	// Save to disk
	if err := e.saveKeys(); err != nil {
		delete(e.keys, id)
		return nil, fmt.Errorf("failed to save key: %w", err)
	}

	return keyPair, nil
}

// ImportKeyPair imports an existing private key into the keystore
// This allows users to use their existing wallet private keys
func (e *SecureEnclave) ImportKeyPair(id string, privateKey []byte, metadata map[string]string) (*KeyPair, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	// Validate private key size (Ed25519=64 bytes, secp256k1=32 bytes)
	if len(privateKey) != 64 && len(privateKey) != 32 {
		return nil, fmt.Errorf("invalid private key size: expected 64 (ed25519) or 32 (secp256k1) bytes, got %d", len(privateKey))
	}

	// Check if key already exists
	if _, exists := e.keys[id]; exists {
		return nil, fmt.Errorf("key %s already exists", id)
	}

	// Derive public key from private key
	publicKey, err := crypto.PublicKeyFromPrivate(privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to derive public key: %w", err)
	}

	if metadata == nil {
		metadata = make(map[string]string)
	}
	if len(privateKey) == 32 {
		metadata["curve"] = "secp256k1"
	} else {
		metadata["curve"] = "ed25519"
	}

	// Create key pair
	keyPair := &KeyPair{
		ID:        id,
		PublicKey: publicKey,
		CreatedAt: time.Now(),
		Metadata:  metadata,
	}

	e.keys[id] = keyPair

	// Save private key to encrypted storage
	if err := e.savePrivateKey(id, privateKey); err != nil {
		delete(e.keys, id)
		return nil, fmt.Errorf("failed to save private key: %w", err)
	}

	// Save to disk
	if err := e.saveKeys(); err != nil {
		delete(e.keys, id)
		return nil, fmt.Errorf("failed to save key: %w", err)
	}

	return keyPair, nil
}

// ImportSeedPhrase imports a BIP39 mnemonic seed phrase and derives keys for all chains
// Returns a map of chain -> key pair for each supported chain
func (e *SecureEnclave) ImportSeedPhrase(id string, mnemonic, passphrase string, metadata map[string]string) (map[string]*KeyPair, error) {
	// Convert mnemonic to seed
	seed, err := MnemonicToSeed(mnemonic, passphrase)
	if err != nil {
		return nil, fmt.Errorf("failed to convert mnemonic to seed: %w", err)
	}

	// Derive keys for all supported chains
	chains := []string{"sui", "0g", "seal", "walrus", "xdc", "solana", "ethereum"}
	keyPairs := make(map[string]*KeyPair)

	for _, chain := range chains {
		// Derive private key for this chain (default path: m/44'/coin'/0'/0/0)
		privateKey, err := SeedToPrivateKey(seed, chain, 0, 0, 0)
		if err != nil {
			return nil, fmt.Errorf("failed to derive key for chain %s: %w", chain, err)
		}

		// Create unique ID for this chain
		chainID := fmt.Sprintf("%s-%s", id, chain)

		// Import key pair
		chainMetadata := make(map[string]string)
		if metadata != nil {
			for k, v := range metadata {
				chainMetadata[k] = v
			}
		}
		chainMetadata["chain"] = chain
		chainMetadata["source"] = "seed_phrase"
		chainMetadata["derivation_path"] = GetDefaultDerivationPath(chain)

		keyPair, err := e.ImportKeyPair(chainID, privateKey, chainMetadata)
		if err != nil {
			return nil, fmt.Errorf("failed to import key for chain %s: %w", chain, err)
		}

		keyPairs[chain] = keyPair
	}

	return keyPairs, nil
}

// DeriveKeyFromZKSecret derives a key pair from a ZK secret
// Uses deterministic key derivation from the secret
func (e *SecureEnclave) DeriveKeyFromZKSecret(id string, secret []byte, chain string, metadata map[string]string) (*KeyPair, error) {
	if len(secret) == 0 {
		return nil, fmt.Errorf("secret is required")
	}
	if !isSupportedChain(chain) {
		return nil, fmt.Errorf("invalid chain")
	}
	// Derive seed from ZK secret using SHA256
	// In production, use a more secure key derivation function
	seed := sha256.Sum256(secret)

	// Derive private key using BIP44 derivation
	privateKey, err := SeedToPrivateKey(seed[:], chain, 0, 0, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to derive key from ZK secret: %w", err)
	}

	// Create metadata
	zkMetadata := make(map[string]string)
	if metadata != nil {
		for k, v := range metadata {
			zkMetadata[k] = v
		}
	}
	zkMetadata["chain"] = chain
	zkMetadata["source"] = "zk_secret"
	zkMetadata["derivation_path"] = GetDefaultDerivationPath(chain)

	// Import key pair
	return e.ImportKeyPair(id, privateKey, zkMetadata)
}

// DeriveKeyFromGoogleID derives a key pair from a Google user ID
// Uses deterministic key derivation from the user ID
func (e *SecureEnclave) DeriveKeyFromGoogleID(id string, googleUserID string, chain string, metadata map[string]string) (*KeyPair, error) {
	if googleUserID == "" {
		return nil, fmt.Errorf("google user id is required")
	}
	if !isSupportedChain(chain) {
		return nil, fmt.Errorf("invalid chain")
	}
	// Derive seed from Google user ID using SHA256
	// In production, use a more secure key derivation function
	seed := sha256.Sum256([]byte("google:" + googleUserID))

	// Derive private key using BIP44 derivation
	privateKey, err := SeedToPrivateKey(seed[:], chain, 0, 0, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to derive key from Google ID: %w", err)
	}

	// Create metadata
	googleMetadata := make(map[string]string)
	if metadata != nil {
		for k, v := range metadata {
			googleMetadata[k] = v
		}
	}
	googleMetadata["chain"] = chain
	googleMetadata["source"] = "google_login"
	googleMetadata["google_user_id"] = googleUserID
	googleMetadata["derivation_path"] = GetDefaultDerivationPath(chain)

	// Import key pair
	return e.ImportKeyPair(id, privateKey, googleMetadata)
}

// GetKeyPair retrieves a key pair by ID
func (e *SecureEnclave) GetKeyPair(id string) (*KeyPair, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	keyPair, exists := e.keys[id]
	if !exists {
		return nil, fmt.Errorf("key %s not found", id)
	}

	return keyPair, nil
}

// ListKeyPairs returns all key pair IDs
func (e *SecureEnclave) ListKeyPairs() []string {
	e.mu.RLock()
	defer e.mu.RUnlock()

	ids := make([]string, 0, len(e.keys))
	for id := range e.keys {
		ids = append(ids, id)
	}
	return ids
}

// DeleteKeyPair deletes a key pair
func (e *SecureEnclave) DeleteKeyPair(id string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if _, exists := e.keys[id]; !exists {
		return fmt.Errorf("key %s not found", id)
	}

	delete(e.keys, id)

	// Save to disk
	if err := e.saveKeys(); err != nil {
		return fmt.Errorf("failed to save keys: %w", err)
	}

	return nil
}

// Sign signs data with the specified key (delegates to crypto layer)
func (e *SecureEnclave) Sign(keyID string, data []byte) ([]byte, error) {
	e.mu.RLock()
	keyPair, exists := e.keys[keyID]
	e.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("key %s not found", keyID)
	}

	// Load private key from encrypted storage
	privateKey, err := e.loadPrivateKey(keyID)
	if err != nil {
		return nil, fmt.Errorf("failed to load private key: %w", err)
	}

	// Sign using crypto layer
	signature, err := crypto.Sign(data, keyPair.PublicKey, privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to sign: %w", err)
	}

	return signature, nil
}

// loadKeys loads keys from disk
func (e *SecureEnclave) loadKeys() error {
	keysFile := filepath.Join(e.keystorePath, "keys.json")

	// Check if file exists
	if _, err := os.Stat(keysFile); os.IsNotExist(err) {
		return nil // No keys file, start fresh
	}

	data, err := os.ReadFile(keysFile)
	if err != nil {
		return fmt.Errorf("failed to read keys file: %w", err)
	}

	if e.encrypted {
		// Decrypt data
		decrypted, err := e.decrypt(data)
		if err != nil {
			return fmt.Errorf("failed to decrypt keys: %w", err)
		}
		data = decrypted
	}

	var keys map[string]*KeyPair
	if err := json.Unmarshal(data, &keys); err != nil {
		return fmt.Errorf("failed to unmarshal keys: %w", err)
	}

	e.keys = keys
	return nil
}

// saveKeys saves keys to disk
func (e *SecureEnclave) saveKeys() error {
	keysFile := filepath.Join(e.keystorePath, "keys.json")

	data, err := json.Marshal(e.keys)
	if err != nil {
		return fmt.Errorf("failed to marshal keys: %w", err)
	}

	if e.encrypted {
		// Encrypt data
		encrypted, err := e.encrypt(data)
		if err != nil {
			return fmt.Errorf("failed to encrypt keys: %w", err)
		}
		data = encrypted
	}

	if err := os.WriteFile(keysFile, data, 0600); err != nil {
		return fmt.Errorf("failed to write keys file: %w", err)
	}

	return nil
}

// loadPrivateKey loads encrypted private key from disk
func (e *SecureEnclave) loadPrivateKey(keyID string) ([]byte, error) {
	keyFile := filepath.Join(e.keystorePath, fmt.Sprintf("%s.key", keyID))

	data, err := os.ReadFile(keyFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read private key file: %w", err)
	}

	if e.encrypted {
		decrypted, err := e.decrypt(data)
		if err != nil {
			return nil, fmt.Errorf("failed to decrypt private key: %w", err)
		}
		return decrypted, nil
	}

	return data, nil
}

// savePrivateKey saves encrypted private key to disk
func (e *SecureEnclave) savePrivateKey(keyID string, privateKey []byte) error {
	keyFile := filepath.Join(e.keystorePath, fmt.Sprintf("%s.key", keyID))

	data := privateKey
	if e.encrypted {
		encrypted, err := e.encrypt(data)
		if err != nil {
			return fmt.Errorf("failed to encrypt private key: %w", err)
		}
		data = encrypted
	}

	if err := os.WriteFile(keyFile, data, 0600); err != nil {
		return fmt.Errorf("failed to write private key file: %w", err)
	}

	return nil
}

// encrypt encrypts data using AES-256-GCM
func (e *SecureEnclave) encrypt(data []byte) ([]byte, error) {
	// Derive key from password
	salt := make([]byte, 16)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, err
	}

	key := pbkdf2.Key([]byte(e.password), salt, 100000, 32, sha256.New)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	ciphertext := gcm.Seal(nonce, nonce, data, nil)

	// Prepend salt
	result := append(salt, ciphertext...)
	return result, nil
}

// decrypt decrypts data using AES-256-GCM
func (e *SecureEnclave) decrypt(data []byte) ([]byte, error) {
	// Extract salt
	salt := data[:16]
	ciphertext := data[16:]

	// Derive key from password
	key := pbkdf2.Key([]byte(e.password), salt, 100000, 32, sha256.New)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, err
	}

	return plaintext, nil
}
