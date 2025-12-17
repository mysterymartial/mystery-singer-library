package crypto

import (
	"testing"
)

func TestGenerateKeyPair(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("Failed to generate key pair: %v", err)
	}

	if len(keyPair.PublicKey) != PublicKeySize {
		t.Errorf("Expected public key size %d, got %d", PublicKeySize, len(keyPair.PublicKey))
	}

	if len(keyPair.PrivateKey) != PrivateKeySize {
		t.Errorf("Expected private key size %d, got %d", PrivateKeySize, len(keyPair.PrivateKey))
	}
}

func TestSignVerify(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("Failed to generate key pair: %v", err)
	}

	message := []byte("Hello, World!")

	signature, err := Sign(message, keyPair.PublicKey, keyPair.PrivateKey)
	if err != nil {
		t.Fatalf("Failed to sign message: %v", err)
	}

	if len(signature) != SignatureSize {
		t.Errorf("Expected signature size %d, got %d", SignatureSize, len(signature))
	}

	err = Verify(signature, message, keyPair.PublicKey)
	if err != nil {
		t.Fatalf("Failed to verify signature: %v", err)
	}
}

func TestSignVerifyInvalid(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("Failed to generate key pair: %v", err)
	}

	message := []byte("Hello, World!")
	invalidMessage := []byte("Hello, World?")
	invalidKeyPair, _ := GenerateKeyPair()

	signature, err := Sign(message, keyPair.PublicKey, keyPair.PrivateKey)
	if err != nil {
		t.Fatalf("Failed to sign message: %v", err)
	}

	// Verify with wrong message
	err = Verify(signature, invalidMessage, keyPair.PublicKey)
	if err == nil {
		t.Error("Expected verification to fail with wrong message")
	}

	// Verify with wrong public key
	err = Verify(signature, message, invalidKeyPair.PublicKey)
	if err == nil {
		t.Error("Expected verification to fail with wrong public key")
	}
}

func BenchmarkGenerateKeyPair(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, err := GenerateKeyPair()
		if err != nil {
			b.Fatalf("Failed to generate key pair: %v", err)
		}
	}
}

func BenchmarkSign(b *testing.B) {
	keyPair, _ := GenerateKeyPair()
	message := []byte("Hello, World!")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := Sign(message, keyPair.PublicKey, keyPair.PrivateKey)
		if err != nil {
			b.Fatalf("Failed to sign: %v", err)
		}
	}
}

func BenchmarkVerify(b *testing.B) {
	keyPair, _ := GenerateKeyPair()
	message := []byte("Hello, World!")
	signature, _ := Sign(message, keyPair.PublicKey, keyPair.PrivateKey)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := Verify(signature, message, keyPair.PublicKey)
		if err != nil {
			b.Fatalf("Failed to verify: %v", err)
		}
	}
}










