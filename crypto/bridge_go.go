// +build tinygo

// Package crypto provides Ed25519 cryptography using pure Go implementation
// This file is used for MCU builds (TinyGo targets)
package crypto

import (
	"crypto/rand"
	"errors"

	"github.com/btcsuite/btcd/btcec/v2"
	btcecdsa "github.com/btcsuite/btcd/btcec/v2/ecdsa"
	"golang.org/x/crypto/ed25519"
)

const (
	PublicKeySize  = ed25519.PublicKeySize  // 32 bytes
	PrivateKeySize = ed25519.PrivateKeySize // 64 bytes
	SignatureSize  = ed25519.SignatureSize  // 64 bytes
)

var (
	ErrInvalidKeySize   = errors.New("invalid key size")
	ErrInvalidSignature = errors.New("invalid signature")
	ErrSignFailed       = errors.New("signing failed")
	ErrVerifyFailed     = errors.New("verification failed")
	ErrKeyGenFailed     = errors.New("key generation failed")
)

// KeyPair represents an Ed25519 key pair
type KeyPair struct {
	PublicKey  []byte
	PrivateKey []byte
}

// GenerateKeyPair generates a new Ed25519 key pair using pure Go implementation
func GenerateKeyPair() (*KeyPair, error) {
	// Generate Ed25519 key pair using golang.org/x/crypto/ed25519
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, ErrKeyGenFailed
	}

	// Ensure private key is 64 bytes (Ed25519 format: 32-byte seed + 32-byte public key)
	// ed25519.GenerateKey already returns 64-byte private key
	if len(privateKey) != PrivateKeySize {
		return nil, ErrKeyGenFailed
	}

	return &KeyPair{
		PublicKey:  publicKey,
		PrivateKey: privateKey,
	}, nil
}

// Sign signs a message with the private key using pure Go implementation
func Sign(message []byte, publicKey, privateKey []byte) ([]byte, error) {
	// secp256k1 signing (Ethereum/XDC): message must be 32-byte digest, private key is 32 bytes.
	if len(privateKey) == 32 {
		if len(message) != 32 {
			return nil, ErrSignFailed
		}
		priv, _ := btcec.PrivKeyFromBytes(privateKey)
		// SignCompact returns 65 bytes: header(27+recid+compressedFlag) || r || s
		compact := btcecdsa.SignCompact(priv, message, false)
		if len(compact) != 65 {
			return nil, ErrSignFailed
		}
		recid := compact[0] - 27
		if recid >= 4 {
			recid -= 4
		}
		sig := make([]byte, 65)
		sig[0] = recid // 0 or 1
		copy(sig[1:], compact[1:])
		return sig, nil
	}

	if len(publicKey) != PublicKeySize {
		return nil, ErrInvalidKeySize
	}
	if len(privateKey) != PrivateKeySize {
		return nil, ErrInvalidKeySize
	}

	// Convert private key to ed25519.PrivateKey type
	ed25519PrivateKey := ed25519.PrivateKey(privateKey)

	// Validate that the provided public key matches the one derived from private key
	derivedPublicKey := ed25519PrivateKey.Public().(ed25519.PublicKey)
	if len(derivedPublicKey) != PublicKeySize {
		return nil, ErrKeyGenFailed
	}

	// Verify public key matches (for consistency)
	for i := 0; i < PublicKeySize; i++ {
		if derivedPublicKey[i] != publicKey[i] {
			return nil, ErrInvalidKeySize
		}
	}

	// Sign message using ed25519
	signature := ed25519.Sign(ed25519PrivateKey, message)

	if len(signature) != SignatureSize {
		return nil, ErrSignFailed
	}

	return signature, nil
}

// Verify verifies a signature using pure Go implementation
func Verify(signature, message, publicKey []byte) error {
	if len(signature) != SignatureSize {
		return ErrInvalidSignature
	}
	if len(publicKey) != PublicKeySize {
		return ErrInvalidKeySize
	}

	// Convert public key to ed25519.PublicKey type
	ed25519PublicKey := ed25519.PublicKey(publicKey)

	// Verify signature using ed25519
	valid := ed25519.Verify(ed25519PublicKey, message, signature)
	if !valid {
		return ErrVerifyFailed
	}

	return nil
}

// PublicKeyFromPrivate derives a public key from a private key
func PublicKeyFromPrivate(privateKey []byte) ([]byte, error) {
	// secp256k1 private key (32 bytes) => return uncompressed public key (65 bytes).
	if len(privateKey) == 32 {
		priv, pub := btcec.PrivKeyFromBytes(privateKey)
		_ = priv
		return pub.SerializeUncompressed(), nil
	}
	if len(privateKey) != PrivateKeySize {
		return nil, ErrInvalidKeySize
	}

	// Convert private key to ed25519.PrivateKey type
	ed25519PrivateKey := ed25519.PrivateKey(privateKey)

	// Extract public key from private key
	// In Ed25519, the public key is the second 32 bytes of the private key
	// But ed25519.PrivateKey.Public() method is the standard way
	publicKey := ed25519PrivateKey.Public().(ed25519.PublicKey)

	if len(publicKey) != PublicKeySize {
		return nil, ErrKeyGenFailed
	}

	return publicKey, nil
}

