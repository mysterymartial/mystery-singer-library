# Project Documentation (mystery-singer-sdk)

This document describes **how the project works**, the **plugin architecture**, **build targets**, and the **public APIs**.

## Architecture (microkernel + plugins)

- **Core**: `core/` provides the microkernel (`core.Kernel`), secure enclave (`core.SecureEnclave`), and shared types.
- **Plugins**: `plugins/<chain>/` implements a blockchain network as a plugin that can be registered into the kernel. Plugins expose methods via `HandleMethod(method, params)` using JSON-RPC 2.0 semantics.
- **API server**: `api/` exposes HTTP endpoints that map to plugin methods.

## Cryptography and key management

Keys live in the **secure enclave** (`core.SecureEnclave`), persisted under the keystore directory.

### Curves used

- **Ed25519**: Sui, Walrus, Seal, 0G, Solana
- **secp256k1 (ECDSA)**: XDC, Ethereum

### Derivation

- BIP39 mnemonic → seed (`core.MnemonicToSeed`)
- Seed → chain key (`core.SeedToPrivateKey`) using BIP44-style paths
  - **Sui/0G/Seal/Walrus**: `m/44'/784'/0'/0/0`
  - **Solana**: `m/44'/501'/0'/0/0`
  - **Ethereum**: `m/44'/60'/0'/0/0`
  - **XDC**: `m/44'/550'/0'/0/0`

## Build targets (Desktop/Web vs MCU)

The repo uses build tags to keep the same codebase working across environments:

- **Desktop/Web**: `!tinygo`
  - HTTP clients via `net/http`
  - crypto uses CGO/libsodium if `cgo` is enabled; otherwise pure-Go Ed25519 fallback
- **MCU**: `tinygo`
  - TinyGo compatible code paths

## Chain plugins

### Sui (`plugins/sui`)

- Signs Sui transactions using Ed25519 keys from the enclave.

### Walrus (`plugins/walrus`)

- Storage-oriented operations (store/retrieve blobs) with platform-specific clients:
  - `client_web.go` (`!tinygo`)
  - `client_mcu.go` (`tinygo`)

### Seal (`plugins/seal`)

- Attestation-oriented operations with platform-specific clients:
  - `client_web.go` (`!tinygo`)
  - `client_mcu.go` (`tinygo`)

### 0G (`plugins/0g`)

- Transaction + storage operations with platform-specific clients.

### XDC (`plugins/xdc`)

- EVM-compatible chain plugin using **secp256k1** keys.

### Solana (`plugins/solana`)

- **Production signing model**: the plugin signs the **transaction message bytes** of a Solana transaction.
- Input: unsigned transaction bytes (base64) with placeholder signature(s).
- Output: updated transaction bytes (base64) with the requested signature position replaced.

JSON-RPC methods:
- `solana.sign`
- `solana.broadcast`
- `solana.getBalance`
- `solana.getTransaction`
- `solana.getLatestBlockhash`

### Ethereum (`plugins/ethereum`)

- **Production signing model**:
  - Legacy (EIP-155): Keccak256 over the legacy signing payload, secp256k1 signature, then RLP encode signed tx.
  - EIP-1559 (type 0x02): Keccak256 over `0x02 || rlp(payload)`, secp256k1 signature, then encode typed tx bytes.
- Output includes `raw_tx` which is what must be broadcast.

JSON-RPC methods:
- `ethereum.sign`
- `ethereum.broadcast`
- `ethereum.getBalance`
- `ethereum.getTransactionCount`
- `ethereum.getTransactionReceipt`

## HTTP API (server)

The API layer provides HTTP endpoints that call into the kernel/plugin methods (see `api/server.go` and `api/handlers.go`).

If you’re integrating from another service, prefer:
- **Ethereum**: `ethereum.sign` → take `raw_tx` → `ethereum.broadcast`
- **Solana**: `solana.sign` → take `transaction_base64` → `solana.broadcast`

## Production hardening knobs (env vars)

### API server

- `API_KEY`: enables API key auth (via `X-API-Key` or `Authorization: Bearer ...`)
- `RATE_LIMIT_RPS`: enables per-IP rate limiting
- `RATE_LIMIT_BURST`: optional burst size (default 10)
- `MAX_BODY_BYTES`: request body limit (default 1048576)

### JSON-RPC client (outbound)

The `comm.JRPCClient` supports **comma-separated failover endpoints**:

- Example: `rpc_url="https://rpc1.example,https://rpc2.example"`

Retry/backoff env vars:

- `JRPC_RETRIES`: number of retries (default 2 → total attempts = retries+1)
- `JRPC_BACKOFF_MS`: base backoff in ms (default 200)
- `JRPC_JITTER_MS`: jitter in ms (default 100)

## Testing

Run all tests:

```bash
go test ./...
```


