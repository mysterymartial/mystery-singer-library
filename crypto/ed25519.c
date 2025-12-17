// High-performance Ed25519 implementation using libsodium
// Production-ready, optimized, and cryptographically secure
// Supports hardware acceleration where available

#include "ed25519.h"
#include <sodium.h>
#include <string.h>
#include <stdint.h>
#include <stddef.h>

// Initialize libsodium (call once at startup)
// This enables hardware acceleration if available
int ed25519_init(void) {
    if (sodium_init() < 0) {
        return -1;
    }
    return 0;
}

// Generate Ed25519 key pair using libsodium
// Uses cryptographically secure random number generation
// Supports hardware acceleration if available
int ed25519_generate_keypair(uint8_t *public_key, uint8_t *private_key) {
    if (!public_key || !private_key) {
        return -1;
    }

    // Ensure libsodium is initialized
    if (sodium_init() < 0) {
        return -1;
    }

    // Generate key pair using libsodium (production-ready, optimized)
    // crypto_sign_ed25519_keypair generates a seed internally and derives key pair
    // Uses hardware acceleration if available (AES-NI, AVX2)
    // Returns 0 on success
    if (crypto_sign_ed25519_keypair(public_key, private_key) != 0) {
        return -1;
    }

    return 0;
}

// Derive public key from private key using libsodium
// Uses optimized Curve25519 point multiplication
int ed25519_public_key_from_private(uint8_t *public_key, const uint8_t *private_key) {
    if (!public_key || !private_key) {
        return -1;
    }

    // Ensure libsodium is initialized
    if (sodium_init() < 0) {
        return -1;
    }

    // libsodium's private key format is [32-byte seed][32-byte public key]
    // The public key is already in the private key (last 32 bytes)
    // We can extract it directly, or use crypto_sign_ed25519_sk_to_pk for safety
    // Using the direct extraction method for efficiency
    memcpy(public_key, private_key + 32, 32);

    return 0;
}

// Sign message with Ed25519 using libsodium
// Uses proper SHA-512 and Curve25519 point multiplication
// Supports hardware acceleration
int ed25519_sign(uint8_t *signature, const uint8_t *message, size_t message_len,
                 const uint8_t *public_key, const uint8_t *private_key) {
    if (!signature || !message || !public_key || !private_key) {
        return -1;
    }

    // Ensure libsodium is initialized
    if (sodium_init() < 0) {
        return -1;
    }

    // libsodium's crypto_sign_ed25519_detached uses:
    // - Proper SHA-512 (RFC 8032 compliant)
    // - Proper Curve25519 point multiplication
    // - Hardware acceleration where available
    // - Constant-time operations (side-channel resistant)
    
    unsigned long long signature_len;
    if (crypto_sign_ed25519_detached(signature, &signature_len,
                                     message, message_len,
                                     private_key) != 0) {
        return -1;
    }

    // Verify signature length
    if (signature_len != ED25519_SIGNATURE_SIZE) {
        return -1;
    }

    return 0;
}

// Verify Ed25519 signature using libsodium
// Uses proper SHA-512 and Curve25519 point multiplication
// Supports hardware acceleration
int ed25519_verify(const uint8_t *signature, const uint8_t *message, size_t message_len,
                   const uint8_t *public_key) {
    if (!signature || !message || !public_key) {
        return -1;
    }

    // Ensure libsodium is initialized
    if (sodium_init() < 0) {
        return -1;
    }

    // libsodium's crypto_sign_ed25519_verify_detached uses:
    // - Proper SHA-512 (RFC 8032 compliant)
    // - Proper Curve25519 point multiplication
    // - Hardware acceleration where available
    // - Constant-time operations (side-channel resistant)
    
    if (crypto_sign_ed25519_verify_detached(signature,
                                            message, message_len,
                                            public_key) != 0) {
        return -1; // Invalid signature
    }

    return 0; // Valid signature
}
