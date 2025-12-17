#ifndef ED25519_H
#define ED25519_H

#include <stdint.h>
#include <stddef.h>

#ifdef __cplusplus
extern "C" {
#endif

// Ed25519 key sizes (RFC 8032)
#define ED25519_PUBLIC_KEY_SIZE  32
#define ED25519_PRIVATE_KEY_SIZE 64
#define ED25519_SIGNATURE_SIZE   64

// Initialize libsodium (call once at startup)
// Enables hardware acceleration if available
// Returns 0 on success, non-zero on error
int ed25519_init(void);

// Generate Ed25519 key pair using libsodium
// Uses cryptographically secure random number generation
// Supports hardware acceleration if available
// public_key: output buffer (32 bytes)
// private_key: output buffer (64 bytes)
// Returns 0 on success, non-zero on error
int ed25519_generate_keypair(uint8_t *public_key, uint8_t *private_key);

// Sign message with Ed25519 using libsodium
// Uses proper SHA-512 and Curve25519 point multiplication
// Supports hardware acceleration
// signature: output buffer (64 bytes)
// message: input message
// message_len: message length
// public_key: public key (32 bytes)
// private_key: private key (64 bytes)
// Returns 0 on success, non-zero on error
int ed25519_sign(uint8_t *signature, const uint8_t *message, size_t message_len,
                 const uint8_t *public_key, const uint8_t *private_key);

// Verify Ed25519 signature using libsodium
// Uses proper SHA-512 and Curve25519 point multiplication
// Supports hardware acceleration
// signature: signature to verify (64 bytes)
// message: message that was signed
// message_len: message length
// public_key: public key (32 bytes)
// Returns 0 if valid, non-zero if invalid
int ed25519_verify(const uint8_t *signature, const uint8_t *message, size_t message_len,
                   const uint8_t *public_key);

// Derive public key from private key using libsodium
// Uses optimized Curve25519 point multiplication
// Supports hardware acceleration
// public_key: output buffer (32 bytes)
// private_key: private key (64 bytes)
// Returns 0 on success, non-zero on error
int ed25519_public_key_from_private(uint8_t *public_key, const uint8_t *private_key);

#ifdef __cplusplus
}
#endif

#endif // ED25519_H
