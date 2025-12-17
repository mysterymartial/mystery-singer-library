//go:build !tinygo && !cgo
// +build !tinygo,!cgo

// Package crypto provides Ed25519 cryptography using pure Go implementation for desktop builds when CGO is disabled.
package crypto

import (
	"crypto/rand"
	"errors"

	"github.com/btcsuite/btcd/btcec/v2"
	btcecdsa "github.com/btcsuite/btcd/btcec/v2/ecdsa"
	"golang.org/x/crypto/ed25519"
)

const (
	PublicKeySize  = ed25519.PublicKeySize
	PrivateKeySize = ed25519.PrivateKeySize
	SignatureSize  = ed25519.SignatureSize
)

var (
	ErrInvalidKeySize   = errors.New("invalid key size")
	ErrInvalidSignature = errors.New("invalid signature")
	ErrSignFailed       = errors.New("signing failed")
	ErrVerifyFailed     = errors.New("verification failed")
	ErrKeyGenFailed     = errors.New("key generation failed")
)

type KeyPair struct {
	PublicKey  []byte
	PrivateKey []byte
}

func GenerateKeyPair() (*KeyPair, error) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, ErrKeyGenFailed
	}
	if len(privateKey) != PrivateKeySize {
		return nil, ErrKeyGenFailed
	}
	return &KeyPair{PublicKey: publicKey, PrivateKey: privateKey}, nil
}

func Sign(message []byte, publicKey, privateKey []byte) ([]byte, error) {
	// secp256k1 signing: message must be 32-byte digest, private key is 32 bytes.
	if len(privateKey) == 32 {
		if len(message) != 32 {
			return nil, ErrSignFailed
		}
		priv, _ := btcec.PrivKeyFromBytes(privateKey)
		compact := btcecdsa.SignCompact(priv, message, false)
		if len(compact) != 65 {
			return nil, ErrSignFailed
		}
		recid := compact[0] - 27
		if recid >= 4 {
			recid -= 4
		}
		sig := make([]byte, 65)
		sig[0] = recid
		copy(sig[1:], compact[1:])
		return sig, nil
	}
	if len(publicKey) != PublicKeySize {
		return nil, ErrInvalidKeySize
	}
	if len(privateKey) != PrivateKeySize {
		return nil, ErrInvalidKeySize
	}
	ed25519PrivateKey := ed25519.PrivateKey(privateKey)
	derivedPublicKey := ed25519PrivateKey.Public().(ed25519.PublicKey)
	if len(derivedPublicKey) != PublicKeySize {
		return nil, ErrKeyGenFailed
	}
	for i := 0; i < PublicKeySize; i++ {
		if derivedPublicKey[i] != publicKey[i] {
			return nil, ErrInvalidKeySize
		}
	}
	signature := ed25519.Sign(ed25519PrivateKey, message)
	if len(signature) != SignatureSize {
		return nil, ErrSignFailed
	}
	return signature, nil
}

func Verify(signature, message, publicKey []byte) error {
	if len(signature) != SignatureSize {
		return ErrInvalidSignature
	}
	if len(publicKey) != PublicKeySize {
		return ErrInvalidKeySize
	}
	ed25519PublicKey := ed25519.PublicKey(publicKey)
	if !ed25519.Verify(ed25519PublicKey, message, signature) {
		return ErrVerifyFailed
	}
	return nil
}

func PublicKeyFromPrivate(privateKey []byte) ([]byte, error) {
	if len(privateKey) == 32 {
		_, pub := btcec.PrivKeyFromBytes(privateKey)
		return pub.SerializeUncompressed(), nil
	}
	if len(privateKey) != PrivateKeySize {
		return nil, ErrInvalidKeySize
	}
	ed25519PrivateKey := ed25519.PrivateKey(privateKey)
	publicKey := ed25519PrivateKey.Public().(ed25519.PublicKey)
	if len(publicKey) != PublicKeySize {
		return nil, ErrKeyGenFailed
	}
	return publicKey, nil
}


