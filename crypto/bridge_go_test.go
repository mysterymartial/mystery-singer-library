// +build tinygo

package crypto

import (
	"testing"
)

// TestPublicKeyFromPrivate tests public key derivation for pure Go implementation
func TestPublicKeyFromPrivate(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("Failed to generate key pair: %v", err)
	}

	// Derive public key from private key
	derivedPublicKey, err := PublicKeyFromPrivate(keyPair.PrivateKey)
	if err != nil {
		t.Fatalf("Failed to derive public key: %v", err)
	}

	// Verify derived public key matches original
	if len(derivedPublicKey) != PublicKeySize {
		t.Errorf("Expected public key size %d, got %d", PublicKeySize, len(derivedPublicKey))
	}

	for i := 0; i < PublicKeySize; i++ {
		if derivedPublicKey[i] != keyPair.PublicKey[i] {
			t.Errorf("Derived public key doesn't match at index %d", i)
		}
	}
}

// TestSignVerifyMultipleMessages tests signing and verifying multiple messages
func TestSignVerifyMultipleMessages(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("Failed to generate key pair: %v", err)
	}

	messages := [][]byte{
		[]byte("Hello, World!"),
		[]byte("Test message 2"),
		[]byte(""),
		[]byte("A very long message that contains multiple words and should still work correctly"),
	}

	for _, message := range messages {
		signature, err := Sign(message, keyPair.PublicKey, keyPair.PrivateKey)
		if err != nil {
			t.Fatalf("Failed to sign message: %v", err)
		}

		if len(signature) != SignatureSize {
			t.Errorf("Expected signature size %d, got %d", SignatureSize, len(signature))
		}

		err = Verify(signature, message, keyPair.PublicKey)
		if err != nil {
			t.Fatalf("Failed to verify signature for message: %v", err)
		}
	}
}








