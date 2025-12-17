# Technical Architecture & Design Writeup
## Mystery  Singer SDK - Complete Technical Documentation

---

## Table of Contents

1. [Executive Summary](#executive-summary)
2. [Architecture Overview](#architecture-overview)
3. [Core Design Patterns](#core-design-patterns)
4. [System Components](#system-components)
5. [Cryptography Layer](#cryptography-layer)
6. [Plugin System](#plugin-system)
7. [Secure Enclave Pattern](#secure-enclave-pattern)
8. [Multi-Platform Support](#multi-platform-support)
9. [Communication Protocols](#communication-protocols)
10. [Library Design Philosophy](#library-design-philosophy)
11. [Why These Choices?](#why-these-choices)
12. [Benefits & Advantages](#benefits--advantages)
13. [Code Organization](#code-organization)

---

## Executive Summary

The Mystery  Singer SDK is a **production-ready, multi-chain cryptographic signing library** built with a **microkernel architecture** that supports **5 blockchain networks** (Sui, Walrus, Seal, 0G Chain, XDC) across **3 deployment platforms** (Desktop/Web, MCU, Server). The architecture emphasizes **modularity, security, extensibility, and cross-platform compatibility** through carefully designed patterns and conditional compilation.

**Key Characteristics:**
- **Microkernel Architecture** - Core kernel with pluggable chain modules
- **Secure Enclave Pattern** - Isolated key management with encrypted storage
- **Conditional Compilation** - Single codebase, multiple platform targets
- **JSON-RPC 2.0 Protocol** - Standardized communication interface
- **Production-Grade Cryptography** - Ed25519 with platform-optimized implementations

---

## Architecture Overview

### High-Level Architecture Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                    Application Layer                              │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐          │
│  │   HTTP API   │  │  WebSocket   │  │  Direct Lib  │          │
│  │   (Server)   │  │   (Server)   │  │   (MCU)      │          │
│  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘          │
└─────────┼──────────────────┼──────────────────┼────────────────┘
          │                  │                  │
          └──────────────────┼──────────────────┘
                             │
┌────────────────────────────┼────────────────────────────────────┐
│                    Microkernel Core                              │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │              Kernel (Plugin Manager)                     │  │
│  │  - Plugin Registry                                        │  │
│  │  - Request Routing                                        │  │
│  │  - Metrics Collection                                     │  │
│  │  - Configuration Management                               │  │
│  └──────────────────────────────────────────────────────────┘  │
│                             │                                    │
│  ┌──────────────────────────┼──────────────────────────────┐  │
│  │              Secure Enclave                              │  │
│  │  - Key Generation                                         │  │
│  │  - Key Storage (AES-256-GCM)                             │  │
│  │  - Key Signing                                            │  │
│  │  - BIP39/BIP44 Support                                    │  │
│  └──────────────────────────┼──────────────────────────────┘  │
└─────────────────────────────┼────────────────────────────────────┘
                               │
┌──────────────────────────────┼──────────────────────────────────┐
│                    Plugin Layer                                  │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐      │
│  │   Sui    │  │  Walrus  │  │   Seal   │  │    0G     │      │
│  │  Plugin  │  │  Plugin  │  │  Plugin  │  │  Plugin   │      │
│  └──────────┘  └──────────┘  └──────────┘  └──────────┘      │
│  ┌──────────┐                                                │
│  │   XDC    │                                                │
│  │  Plugin  │                                                │
│  └──────────┘                                                │
└────────────────────────────────────────────────────────────────┘
                               │
┌──────────────────────────────┼──────────────────────────────────┐
│              Cryptography Layer (Conditional)                    │
│  ┌──────────────────────────┐  ┌──────────────────────────┐   │
│  │  Desktop/Web: libsodium  │  │  MCU: Pure Go Ed25519    │   │
│  │  - Hardware Accelerated   │  │  - TinyGo Compatible     │   │
│  │  - CGO Enabled            │  │  - No CGO                │   │
│  │  - Production Optimized   │  │  - Memory Efficient      │   │
│  └──────────────────────────┘  └──────────────────────────┘   │
└──────────────────────────────────────────────────────────────────┘
```

### Architecture Principles

1. **Separation of Concerns** - Each layer has a single, well-defined responsibility
2. **Dependency Inversion** - High-level modules depend on abstractions (Plugin interface)
3. **Open/Closed Principle** - Open for extension (new plugins), closed for modification
4. **Single Responsibility** - Each component does one thing well
5. **Platform Abstraction** - Platform-specific code isolated via build tags

---

## Core Design Patterns

### 1. Microkernel Pattern

**What It Is:**
The microkernel pattern provides a minimal core (kernel) with pluggable extensions (plugins). The kernel handles routing, lifecycle, and coordination, while plugins implement specific functionality.

**Implementation:**

```go
// core/kernel.go
type Kernel struct {
    registry   *PluginRegistry  // Manages all plugins
    enclave    *SecureEnclave   // Secure key storage
    metrics    *Metrics         // Performance tracking
    mu         sync.RWMutex     // Thread safety
    started    bool             // Lifecycle state
    config     map[string]interface{} // Configuration
}
```

**Why This Pattern:**
- **Extensibility**: Add new chains without modifying core code
- **Modularity**: Each chain is independent and testable
- **Maintainability**: Changes to one plugin don't affect others
- **Scalability**: Easy to add new features (hardware wallets, ZK proofs, etc.)

**How It Works:**
1. Kernel initializes with a plugin registry
2. Plugins register themselves with the kernel
3. Requests are routed to plugins via method names (`sui.sign`, `0g.broadcast`)
4. Kernel coordinates between plugins and core services (enclave, metrics)

**Benefits:**
- ✅ New chains added in days, not weeks
- ✅ Isolated testing per plugin
- ✅ Hot-pluggable plugins (can add/remove at runtime)
- ✅ Consistent interface across all chains

---

### 2. Secure Enclave Pattern

**What It Is:**
The secure enclave pattern isolates sensitive operations (key management, signing) in a protected boundary with strict access controls and encrypted storage.

**Implementation:**

```go
// core/keystore.go
type SecureEnclave struct {
    keystorePath string              // Encrypted storage location
    password     string              // Encryption key (never stored)
    keys         map[string]*KeyPair // In-memory key cache
    mu           sync.RWMutex        // Thread-safe access
    encrypted    bool                // Encryption enabled flag
}
```

**Key Features:**
- **Encrypted Storage**: AES-256-GCM with PBKDF2 key derivation (100,000 iterations)
- **File Permissions**: Restricted access (0600 for keys, 0700 for directories)
- **In-Memory Protection**: Private keys only loaded when needed
- **BIP39/BIP44 Support**: Standard wallet derivation paths

**Why This Pattern:**
- **Security**: Private keys never exposed in plaintext
- **Compliance**: Meets security standards for key management
- **Portability**: Works across platforms (file-based storage)
- **Recovery**: Supports seed phrase import/export

**How It Works:**
1. Keys generated using cryptographically secure random number generator
2. Private keys encrypted with AES-256-GCM before storage
3. Encryption key derived from password using PBKDF2
4. Keys loaded into memory only when signing operations occur
5. Memory cleared after use (Go GC handles cleanup)

**Encryption Flow:**
```
Password → PBKDF2 (100k iterations) → AES-256 Key
Private Key → AES-256-GCM Encryption → Encrypted File
```

**Benefits:**
- ✅ Private keys encrypted at rest
- ✅ No plaintext key exposure
- ✅ Standard wallet compatibility (BIP39/BIP44)
- ✅ Hardware wallet support (Ledger)

---

### 3. Plugin Interface Pattern

**What It Is:**
All blockchain integrations implement a common `Plugin` interface, ensuring consistent behavior and easy extensibility.

**Interface Definition:**

```go
// core/plugin.go
type Plugin interface {
    Name() string                                    // Plugin identifier
    Version() string                                 // Version info
    Initialize(config map[string]interface{}) error   // Setup
    Shutdown() error                                 // Cleanup
    HandleMethod(method string, params json.RawMessage) (json.RawMessage, error)
}
```

**Why This Pattern:**
- **Consistency**: All plugins behave the same way
- **Type Safety**: Compile-time guarantees of interface compliance
- **Testability**: Easy to mock plugins for testing
- **Polymorphism**: Kernel treats all plugins uniformly

**Example Implementation:**

```go
// plugins/sui/plugin.go
type Plugin struct {
    config    map[string]interface{}
    kernel    *core.Kernel
    rpcURL    string
    jrpcClient *comm.JRPCClient
}

func (p *Plugin) HandleMethod(method string, params json.RawMessage) (json.RawMessage, error) {
    switch method {
    case "sui.sign":
        return p.handleSign(params)
    case "sui.broadcast":
        return p.handleBroadcast(params)
    // ... more methods
    }
}
```

**Benefits:**
- ✅ Uniform API across all chains
- ✅ Easy to add new chains (implement interface)
- ✅ Consistent error handling
- ✅ Standardized method naming (`chain.method`)

---

### 4. Conditional Compilation Pattern

**What It Is:**
Using Go build tags (`// +build`) to compile different code paths for different platforms while maintaining a single codebase.

**Implementation:**

```go
// crypto/bridge_go.go
// +build !tinygo

// Desktop/Web: Uses libsodium (CGO)
import "C"
// ... libsodium C bindings

// crypto/bridge_go.go (TinyGo version)
// +build tinygo

// MCU: Uses pure Go Ed25519
import "golang.org/x/crypto/ed25519"
// ... pure Go implementation
```

**Why This Pattern:**
- **Single Codebase**: One source tree for all platforms
- **Platform Optimization**: Best implementation per platform
- **Maintainability**: Changes propagate to all platforms
- **No Runtime Overhead**: Compile-time decisions, zero runtime cost

**Build Tags Used:**
- `tinygo` - MCU builds (Arduino, ESP32, Pico, etc.)
- `!tinygo` - Desktop/Web builds (Linux, Windows, macOS, WebAssembly)

**Benefits:**
- ✅ One codebase, multiple targets
- ✅ Platform-optimized cryptography
- ✅ No runtime platform detection needed
- ✅ Smaller binaries for MCU (no CGO overhead)

---

### 5. JSON-RPC 2.0 Protocol

**What It Is:**
Standard JSON-RPC 2.0 protocol for all communication, ensuring interoperability and simplicity.

**Implementation:**

```go
// comm/jrpc.go
type JSONRPCRequest struct {
    JSONRPC string          `json:"jsonrpc"` // Always "2.0"
    ID      interface{}     `json:"id"`      // Request identifier
    Method  string          `json:"method"`  // "sui.sign", "0g.broadcast"
    Params  json.RawMessage `json:"params"`  // Method parameters
}
```

**Why This Pattern:**
- **Standard Protocol**: Industry-standard, well-documented
- **Language Agnostic**: Works with any JSON-RPC client
- **Simple**: Easy to implement and debug
- **Extensible**: Easy to add new methods

**Method Naming Convention:**
- Format: `{chain}.{action}`
- Examples: `sui.sign`, `0g.broadcast`, `walrus.store`, `seal.attest`

**Benefits:**
- ✅ Works on web, desktop, and MCU
- ✅ Standard protocol (no custom protocol needed)
- ✅ Easy integration with existing tools
- ✅ Human-readable (JSON format)

---

## System Components

### 1. Kernel (`core/kernel.go`)

**Purpose:** Central coordinator that manages plugins, routes requests, and provides core services.

**Key Responsibilities:**
- Plugin registration and lifecycle management
- Request routing (`sui.sign` → Sui plugin)
- Metrics collection (transactions, errors, latency)
- Configuration management
- Thread-safe operations

**Key Methods:**
```go
NewKernel()              // Create kernel instance
RegisterPlugin()         // Add new plugin
Start()                  // Initialize all plugins
Stop()                   // Shutdown all plugins
HandleJSONRPC()          // Route JSON-RPC requests
GetEnclave()             // Access secure enclave
GetMetrics()             // Get performance metrics
```

**Design Decisions:**
- **Thread-Safe**: All operations protected with `sync.RWMutex`
- **Lifecycle Management**: Explicit Start/Stop for clean initialization
- **Metrics Integration**: Built-in Prometheus metrics collection
- **Error Handling**: Comprehensive error propagation

---

### 2. Plugin Registry (`core/plugin.go`)

**Purpose:** Manages plugin registration, lookup, and lifecycle.

**Key Responsibilities:**
- Store registered plugins in a map
- Route method calls to appropriate plugins
- Initialize and shutdown plugins
- Thread-safe plugin access

**Implementation:**
```go
type PluginRegistry struct {
    plugins map[string]Plugin  // Plugin name → Plugin instance
    mu      sync.RWMutex       // Thread safety
}
```

**Why Separate Registry:**
- **Single Responsibility**: Kernel focuses on coordination, registry handles storage
- **Testability**: Can test registry independently
- **Extensibility**: Easy to add plugin discovery, hot-reloading, etc.

---

### 3. Secure Enclave (`core/keystore.go`)

**Purpose:** Secure key management with encrypted storage and signing operations.

**Key Features:**
- **Key Generation**: Ed25519 key pairs using secure random
- **Key Storage**: AES-256-GCM encrypted files
- **Key Import**: Support for existing private keys and seed phrases
- **Key Signing**: Delegates to cryptography layer
- **BIP39/BIP44**: Standard wallet derivation paths

**Security Measures:**
- **Encryption**: AES-256-GCM (authenticated encryption)
- **Key Derivation**: PBKDF2 with 100,000 iterations
- **File Permissions**: 0600 (keys), 0700 (directories)
- **Memory Management**: Keys loaded only when needed

**Key Methods:**
```go
GenerateKeyPair()         // Create new key pair
ImportKeyPair()          // Import existing private key
ImportSeedPhrase()       // Import BIP39 mnemonic
Sign()                   // Sign data with key
GetKeyPair()             // Retrieve key metadata
ListKeyPairs()           // List all keys
DeleteKeyPair()          // Remove key
```

---

### 4. Cryptography Layer (`crypto/`)

**Purpose:** Platform-optimized Ed25519 cryptography implementation.

**Two Implementations:**

#### Desktop/Web (`crypto/bridge_cgo.go`)
- **Library**: libsodium (production-grade C library)
- **Features**: Hardware acceleration (AES-NI, AVX2), constant-time operations
- **Build**: CGO enabled (`CGO_ENABLED=1`)
- **Performance**: Optimized C implementation

#### MCU (`crypto/bridge_go.go` with `tinygo` tag)
- **Library**: `golang.org/x/crypto/ed25519` (pure Go)
- **Features**: TinyGo compatible, no CGO dependencies
- **Build**: CGO disabled (`CGO_ENABLED=0`)
- **Size**: Smaller binary, memory efficient

**Why Two Implementations:**
- **Performance**: libsodium is faster on desktop/web (hardware acceleration)
- **Compatibility**: Pure Go works on MCU (TinyGo doesn't support CGO)
- **Security**: Both are production-grade, RFC 8032 compliant

**Interface:**
```go
GenerateKeyPair()              // Create Ed25519 key pair
Sign(message, pubKey, privKey) // Sign message
Verify(signature, message, pubKey) // Verify signature
PublicKeyFromPrivate(privKey)  // Derive public key
```

---

### 5. Communication Layer (`comm/`)

**Purpose:** Handles all network communication and protocol implementation.

**Components:**

#### JSON-RPC Client (`comm/jrpc_client.go`)
- HTTP client for JSON-RPC 2.0 requests
- Used by plugins to communicate with blockchain networks
- Handles request/response serialization

#### JSON-RPC Handler (`comm/jrpc.go`)
- Server-side JSON-RPC 2.0 handler
- Validates requests, routes to methods, formats responses
- Standard error codes (-32600 to -32700)

#### Transport Layer (`comm/transport.go`)
- Abstract transport interface
- Implementations: HTTP, WebSocket, UART (for MCU)
- Allows switching transports without changing plugin code

**Why Separate Layer:**
- **Abstraction**: Plugins don't need to know transport details
- **Testability**: Can mock transport for testing
- **Flexibility**: Easy to add new transports (gRPC, etc.)

---

### 6. API Layer (`api/`)

**Purpose:** HTTP/WebSocket API server for desktop/web deployments.

**Components:**

#### Server (`api/server.go`)
- HTTP server with graceful shutdown
- Plugin registration and kernel initialization
- Route setup and middleware

#### Handlers (`api/handlers.go`)
- HTTP request handlers for each endpoint
- Request validation and response formatting
- Integration with kernel for business logic

#### Middleware (`api/middleware.go`)
- Rate limiting
- Request logging
- CORS support
- Authentication (JWT)

**Features:**
- **RESTful API**: `/api/v1/{chain}/{action}`
- **JSON-RPC Endpoint**: `/api/v1/jrpc`
- **Health Check**: `/health`
- **Metrics**: `/metrics` (Prometheus format)

---

## Cryptography Layer

### Ed25519 Implementation

**Why Ed25519:**
- **Fast**: Faster than ECDSA (especially signing)
- **Secure**: 128-bit security level
- **Small**: 32-byte public keys, 64-byte signatures
- **Standard**: RFC 8032 compliant
- **Multi-Chain**: Supported by Sui, 0G, Seal, Walrus

### Platform-Specific Implementations

#### Desktop/Web: libsodium

**Why libsodium:**
- **Production-Grade**: Battle-tested, used by major projects
- **Hardware Acceleration**: AES-NI, AVX2 optimizations
- **Constant-Time**: Side-channel resistant
- **Well-Maintained**: Active development, security audits

**Implementation:**
```c
// crypto/ed25519.c (C bindings)
#include <sodium.h>

int ed25519_sign(unsigned char *signature,
                 const unsigned char *message,
                 size_t message_len,
                 const unsigned char *private_key) {
    return crypto_sign_ed25519_detached(signature, NULL,
                                        message, message_len,
                                        private_key);
}
```

**Build Requirements:**
- C compiler (GCC/Clang)
- libsodium development headers
- pkg-config

#### MCU: Pure Go Ed25519

**Why Pure Go:**
- **TinyGo Compatible**: No CGO dependencies
- **Small Binary**: Optimized for MCU memory constraints
- **Portable**: Works on any Go-supported platform
- **Production-Ready**: `golang.org/x/crypto/ed25519` is standard library quality

**Implementation:**
```go
// crypto/bridge_go.go
// +build tinygo

import "golang.org/x/crypto/ed25519"

func Sign(message []byte, publicKey, privateKey []byte) ([]byte, error) {
    ed25519PrivateKey := ed25519.PrivateKey(privateKey)
    signature := ed25519.Sign(ed25519PrivateKey, message)
    return signature, nil
}
```

**Build Requirements:**
- TinyGo compiler
- No C dependencies

---

## Plugin System

### Plugin Architecture

Each blockchain network is implemented as a plugin that:
1. Implements the `Plugin` interface
2. Handles chain-specific methods
3. Communicates with blockchain via JSON-RPC
4. Uses kernel's secure enclave for signing

### Plugin Structure

```
plugins/
├── sui/
│   ├── plugin.go          # Plugin implementation
│   ├── transaction.go     # Transaction building/signing
│   └── sui_test.go        # Unit tests
├── 0g/
│   ├── plugin.go
│   ├── transaction.go
│   ├── storage.go         # 0G DA storage
│   ├── client_web.go      # Web: Uses SDK
│   ├── client_mcu.go      # MCU: Uses JSON-RPC
│   └── 0g_test.go
├── walrus/
│   ├── plugin.go
│   ├── storage.go
│   └── walrus_test.go
├── seal/
│   ├── plugin.go
│   ├── sealing.go
│   └── seal_test.go
└── xdc/
    ├── plugin.go
    ├── transaction.go
    ├── rlp.go            # RLP encoding (Ethereum-compatible)
    └── xdc_test.go
```

### Plugin Lifecycle

1. **Registration**: Plugin registered with kernel via `RegisterPlugin()`
2. **Initialization**: `Initialize()` called with configuration
3. **Operation**: `HandleMethod()` called for each request
4. **Shutdown**: `Shutdown()` called for cleanup

### Example: Sui Plugin

```go
// plugins/sui/plugin.go
type Plugin struct {
    config    map[string]interface{}
    kernel    *core.Kernel
    rpcURL    string
    jrpcClient *comm.JRPCClient
}

func (p *Plugin) HandleMethod(method string, params json.RawMessage) (json.RawMessage, error) {
    switch method {
    case "sui.sign":
        return p.handleSign(params)
    case "sui.broadcast":
        return p.handleBroadcast(params)
    // ... more methods
    }
}

func (p *Plugin) handleSign(params json.RawMessage) (json.RawMessage, error) {
    // 1. Parse request
    var req struct {
        Transaction map[string]interface{} `json:"transaction"`
        KeyID       string                  `json:"key_id"`
    }
    json.Unmarshal(params, &req)
    
    // 2. Build transaction
    tx := p.buildTransaction(req.Transaction)
    
    // 3. Sign using kernel's enclave
    signedTx := p.signTransaction(tx, req.KeyID)
    
    // 4. Return result
    return json.Marshal(signedTx)
}
```

### Adding a New Plugin

**Steps:**
1. Create plugin directory: `plugins/newchain/`
2. Implement `Plugin` interface
3. Register in `api/server.go`:
   ```go
   newchainPlugin := newchain.NewPlugin()
   kernel.RegisterPlugin(newchainPlugin)
   ```
4. Add API routes in `api/server.go`
5. Write tests

**Why This Works:**
- **Minimal Changes**: Only add plugin, no core changes
- **Isolated**: Plugin bugs don't affect other chains
- **Testable**: Can test plugin independently

---

## Secure Enclave Pattern

### Design Principles

1. **Isolation**: Keys stored separately from application code
2. **Encryption**: All keys encrypted at rest
3. **Access Control**: Strict file permissions
4. **Minimal Exposure**: Keys loaded only when needed

### Storage Structure

```
keystore/
├── keys.json              # Encrypted key metadata (public keys only)
├── key-1.key             # Encrypted private key
├── key-2.key             # Encrypted private key
└── ...
```

### Encryption Details

**Algorithm**: AES-256-GCM (Galois/Counter Mode)
- **Key Size**: 256 bits (32 bytes)
- **IV/Nonce**: 12 bytes (GCM standard)
- **Authentication**: Built-in (GCM provides authentication)

**Key Derivation**: PBKDF2
- **Function**: SHA-256
- **Iterations**: 100,000
- **Salt**: 16 bytes (random, stored with ciphertext)
- **Output**: 32 bytes (AES-256 key)

**Encryption Flow:**
```
1. Generate random salt (16 bytes)
2. Derive key: PBKDF2(password, salt, 100000, SHA-256) → 32 bytes
3. Generate random nonce (12 bytes)
4. Encrypt: AES-256-GCM(key, nonce, private_key) → ciphertext
5. Store: salt || nonce || ciphertext
```

**Decryption Flow:**
```
1. Read encrypted file
2. Extract salt (first 16 bytes)
3. Derive key: PBKDF2(password, salt, 100000, SHA-256)
4. Extract nonce (next 12 bytes)
5. Decrypt: AES-256-GCM(key, nonce, ciphertext) → private_key
```

### Key Operations

**Generate:**
```go
keyPair, err := enclave.GenerateKeyPair("key-1", metadata)
// 1. Generate Ed25519 key pair
// 2. Encrypt private key
// 3. Save to disk
// 4. Store metadata (public key only)
```

**Sign:**
```go
signature, err := enclave.Sign("key-1", message)
// 1. Load encrypted private key
// 2. Decrypt private key
// 3. Sign message
// 4. Return signature (private key cleared by GC)
```

**Import:**
```go
keyPair, err := enclave.ImportKeyPair("key-1", privateKey, metadata)
// 1. Validate private key format
// 2. Derive public key
// 3. Encrypt and save
```

**BIP39 Import:**
```go
keyPairs, err := enclave.ImportSeedPhrase("wallet-1", mnemonic, passphrase, metadata)
// 1. Convert mnemonic to seed (BIP39)
// 2. Derive keys for each chain (BIP44)
// 3. Import each key pair
// 4. Return map of chain → key pair
```

---

## Multi-Platform Support

### Platform Targets

1. **Desktop/Web** (Linux, Windows, macOS, WebAssembly)
2. **MCU** (Arduino, ESP32, ESP8266, Raspberry Pi Pico, STM32)
3. **Server** (Same as desktop, but optimized for server workloads)

### Conditional Compilation Strategy

**Build Tags:**
- `tinygo` - MCU builds
- `!tinygo` - Desktop/Web builds
- `cgo` - CGO-enabled builds (libsodium)
- `!cgo` - Pure Go builds

**File Organization:**
```
crypto/
├── bridge_cgo.go      // +build !tinygo,cgo
├── bridge_go.go       // +build !tinygo,!cgo
└── bridge_go.go       // +build tinygo

plugins/0g/
├── client_web.go      // +build !tinygo
└── client_mcu.go      // +build tinygo
```

### Platform-Specific Code Paths

#### Desktop/Web
- **Cryptography**: libsodium (CGO)
- **HTTP Client**: `net/http` (standard library)
- **Storage**: File system
- **Build**: `go build` with CGO

#### MCU
- **Cryptography**: Pure Go Ed25519
- **HTTP Client**: TinyGo-compatible HTTP (if network available)
- **Storage**: File system (if available) or in-memory
- **Build**: `tinygo build -target=arduino`

### MCU Usage Modes

**1. Direct Library Usage** (Like Adafruit)
```go
// MCU code
kernel, _ := core.NewKernel("/keystore", "password", false)
kernel.RegisterPlugin(sui.NewPlugin())
kernel.Start()

result, _ := kernel.HandleMethod("sui.sign", params)
// No HTTP, no network - direct function calls
```

**2. HTTP Server Mode** (MCU with network)
```go
// MCU runs HTTP server
http.HandleFunc("/api/v1/jrpc", kernel.HandleJSONRPC)
http.ListenAndServe(":8080", nil)
// Others connect via HTTP
```

**3. Serial/UART Mode** (MCU without network)
```go
// MCU listens on serial port
uart := comm.NewUART("/dev/ttyUSB0")
for {
    request := uart.Read()
    response := kernel.HandleJSONRPC(request)
    uart.Write(response)
}
```

---

## Communication Protocols

### JSON-RPC 2.0

**Why JSON-RPC 2.0:**
- **Standard**: Industry-standard protocol
- **Simple**: Easy to implement and debug
- **Language Agnostic**: Works with any language
- **Extensible**: Easy to add new methods

**Request Format:**
```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "sui.sign",
  "params": {
    "transaction": {...},
    "key_id": "key-1"
  }
}
```

**Response Format:**
```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "signature": "0x...",
    "public_key": "0x..."
  }
}
```

**Error Format:**
```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "error": {
    "code": -32603,
    "message": "Internal error",
    "data": "error details"
  }
}
```

### Transport Layers

**HTTP:**
- Standard HTTP POST requests
- Content-Type: `application/json`
- Used for server and MCU (with network)

**WebSocket:**
- Persistent connection
- Real-time bidirectional communication
- Used for server (optional)

**UART/Serial:**
- Direct serial communication
- Used for MCU without network
- Binary or text protocol

---

## Library Design Philosophy

### Design Goals

1. **Simplicity**: Easy to use, like Adafruit libraries
2. **Security**: Production-grade cryptography and key management
3. **Portability**: Works on desktop, web, and MCU
4. **Extensibility**: Easy to add new chains and features
5. **Performance**: Optimized for each platform

### API Design Principles

**1. Consistent Interface**
- All chains use same method naming: `{chain}.{action}`
- Same request/response format across chains
- Uniform error handling

**2. Minimal Dependencies**
- Core: Standard library + crypto libraries
- Plugins: Only JSON-RPC client
- No heavy frameworks

**3. Type Safety**
- Strong typing with Go's type system
- Compile-time error checking
- No runtime type assertions (where possible)

**4. Error Handling**
- Explicit error returns (no panics)
- Detailed error messages
- Standard error codes

### Code Organization

```
mystery-singer-sdk/
├── core/              # Core kernel and services
│   ├── kernel.go      # Microkernel
│   ├── plugin.go      # Plugin interface and registry
│   ├── keystore.go    # Secure enclave
│   ├── logger.go      # Logging
│   └── prometheus.go  # Metrics
├── crypto/            # Cryptography layer
│   ├── bridge_cgo.go  # libsodium (desktop/web)
│   └── bridge_go.go   # Pure Go (MCU)
├── plugins/           # Blockchain plugins
│   ├── sui/
│   ├── 0g/
│   ├── walrus/
│   ├── seal/
│   └── xdc/
├── api/               # HTTP/WebSocket API
│   ├── server.go      # HTTP server
│   ├── handlers.go    # Request handlers
│   └── middleware.go  # Middleware
├── comm/              # Communication layer
│   ├── jrpc.go        # JSON-RPC handler
│   ├── jrpc_client.go # JSON-RPC client
│   └── transport.go   # Transport abstraction
├── config/            # Configuration
├── zk/                # Zero-knowledge proofs
└── cmd/               # Application entry points
    └── server/        # Server main
```

---

## Why These Choices?

### Why Microkernel?

**Problem**: Need to support multiple blockchains with different protocols.

**Solution**: Microkernel allows adding new chains as plugins without modifying core.

**Benefits:**
- ✅ Add new chain in days (not weeks)
- ✅ Isolated testing per chain
- ✅ No breaking changes when adding chains
- ✅ Consistent interface

**Alternatives Considered:**
- **Monolithic**: Would require core changes for each chain ❌
- **Service Mesh**: Too complex for this use case ❌
- **Microkernel**: Perfect balance of simplicity and extensibility ✅

---

### Why Secure Enclave Pattern?

**Problem**: Need secure key storage that works across platforms.

**Solution**: Encrypted file-based storage with strict access controls.

**Benefits:**
- ✅ Keys encrypted at rest
- ✅ Works on all platforms (file system)
- ✅ No external dependencies (no HSM required)
- ✅ Standard wallet compatibility (BIP39/BIP44)

**Alternatives Considered:**
- **HSM**: Too expensive, not portable ❌
- **Cloud KMS**: Requires internet, vendor lock-in ❌
- **Plaintext Storage**: Security risk ❌
- **Secure Enclave**: Best balance of security and portability ✅

---

### Why Conditional Compilation?

**Problem**: Need different implementations for desktop (libsodium) and MCU (pure Go).

**Solution**: Build tags to compile different code paths.

**Benefits:**
- ✅ Single codebase for all platforms
- ✅ Platform-optimized implementations
- ✅ No runtime overhead
- ✅ Easy maintenance

**Alternatives Considered:**
- **Runtime Detection**: Runtime overhead, larger binaries ❌
- **Separate Repositories**: Code duplication, maintenance burden ❌
- **Conditional Compilation**: Best solution ✅

---

### Why JSON-RPC 2.0?

**Problem**: Need a simple, standard protocol that works everywhere.

**Solution**: JSON-RPC 2.0 (industry standard).

**Benefits:**
- ✅ Standard protocol (no custom protocol)
- ✅ Works on web, desktop, MCU
- ✅ Easy to debug (human-readable JSON)
- ✅ Language agnostic

**Alternatives Considered:**
- **gRPC**: Too complex, not supported on MCU ❌
- **Custom Protocol**: Maintenance burden ❌
- **JSON-RPC 2.0**: Perfect fit ✅

---

### Why Ed25519?

**Problem**: Need fast, secure, small signatures for blockchain.

**Solution**: Ed25519 (RFC 8032).

**Benefits:**
- ✅ Fast signing (faster than ECDSA)
- ✅ Small signatures (64 bytes)
- ✅ 128-bit security
- ✅ Supported by all target chains

**Alternatives Considered:**
- **ECDSA**: Slower, larger signatures ❌
- **RSA**: Much slower, very large keys ❌
- **Ed25519**: Best choice ✅

---

## Benefits & Advantages

### 1. Developer Experience

**Simple API:**
```go
// Initialize
kernel, _ := core.NewKernel("./keystore", "password", true)
kernel.RegisterPlugin(sui.NewPlugin())
kernel.Start()

// Use
result, _ := kernel.HandleMethod("sui.sign", params)
```

**Like Adafruit Libraries:**
- Import and use
- No complex setup
- Works out of the box

### 2. Security

**Production-Grade:**
- ✅ Ed25519 cryptography (RFC 8032)
- ✅ AES-256-GCM encryption
- ✅ PBKDF2 key derivation (100k iterations)
- ✅ Constant-time operations (side-channel resistant)

**Best Practices:**
- ✅ Keys encrypted at rest
- ✅ Secure file permissions
- ✅ No plaintext key exposure
- ✅ Hardware wallet support

### 3. Portability

**Multi-Platform:**
- ✅ Desktop (Linux, Windows, macOS)
- ✅ Web (WebAssembly)
- ✅ MCU (Arduino, ESP32, Pico, STM32)
- ✅ Server (Kubernetes, Docker)

**Single Codebase:**
- ✅ One source tree
- ✅ Conditional compilation
- ✅ Platform-optimized builds

### 4. Extensibility

**Easy to Extend:**
- ✅ Add new chains (implement Plugin interface)
- ✅ Add new features (hardware wallets, ZK proofs)
- ✅ Add new transports (gRPC, etc.)

**No Breaking Changes:**
- ✅ Plugins are isolated
- ✅ Core API is stable
- ✅ Backward compatible

### 5. Performance

**Optimized:**
- ✅ Desktop: Hardware-accelerated libsodium
- ✅ MCU: Memory-efficient pure Go
- ✅ Server: Concurrent request handling

**Metrics:**
- ✅ Prometheus integration
- ✅ Transaction latency tracking
- ✅ Error rate monitoring

### 6. Production Readiness

**Deployment:**
- ✅ Docker & Docker Compose
- ✅ Kubernetes manifests
- ✅ CI/CD pipelines
- ✅ Health checks

**Monitoring:**
- ✅ Prometheus metrics
- ✅ Structured logging
- ✅ Email alerting
- ✅ Grafana dashboards

**Testing:**
- ✅ 60+ test functions
- ✅ 250+ test cases
- ✅ Integration tests
- ✅ Edge case tests

---

## Code Organization

### Directory Structure

```
mystery-singer-sdk/
├── core/                    # Core kernel and services
│   ├── kernel.go           # Microkernel implementation
│   ├── plugin.go           # Plugin interface and registry
│   ├── keystore.go         # Secure enclave (key management)
│   ├── logger.go           # Structured logging
│   ├── prometheus.go       # Metrics collection
│   ├── types.go            # Core types
│   └── bip39.go            # BIP39 mnemonic support
│
├── crypto/                  # Cryptography layer
│   ├── bridge_cgo.go       # libsodium bindings (desktop/web)
│   ├── bridge_go.go         # Pure Go Ed25519 (MCU)
│   ├── ed25519.c           # C implementation (libsodium)
│   └── ed25519.h            # C headers
│
├── plugins/                 # Blockchain plugins
│   ├── sui/                # Sui blockchain
│   │   ├── plugin.go       # Plugin implementation
│   │   └── transaction.go  # Transaction building
│   ├── 0g/                 # 0G Chain
│   │   ├── plugin.go
│   │   ├── transaction.go
│   │   ├── storage.go      # 0G DA storage
│   │   ├── client_web.go   # Web: Uses SDK
│   │   └── client_mcu.go   # MCU: Uses JSON-RPC
│   ├── walrus/             # Walrus storage
│   ├── seal/               # Seal attestation
│   └── xdc/                # XDC Network
│
├── api/                     # HTTP/WebSocket API
│   ├── server.go           # HTTP server
│   ├── handlers.go         # Request handlers
│   ├── middleware.go       # Middleware (rate limiting, etc.)
│   ├── wallet_handlers.go  # Wallet operations
│   ├── hardware_handlers.go # Hardware wallet support
│   └── zk_handlers.go      # Zero-knowledge login
│
├── comm/                    # Communication layer
│   ├── jrpc.go             # JSON-RPC 2.0 handler
│   ├── jrpc_client.go      # JSON-RPC client
│   ├── transport.go        # Transport abstraction
│   ├── http.go             # HTTP transport
│   └── uart.go             # UART transport (MCU)
│
├── config/                  # Configuration
│   └── network.go          # Network configuration
│
├── zk/                      # Zero-knowledge proofs
│   ├── zk.go               # ZK service
│   ├── circuit.go          # ZK circuit (gnark)
│   └── gnark_service.go    # gnark integration
│
├── test/                    # Integration tests
│   ├── integration_test.go
│   ├── edge_cases_test.go
│   ├── boundary_tests.go
│   └── benchmark_test.go
│
├── cmd/                     # Application entry points
│   └── server/             # Server main
│       └── main.go
│
├── examples/                # Usage examples
│   ├── web/                # Web examples
│   ├── arduino/            # Arduino examples
│   ├── esp32/              # ESP32 examples
│   └── pico/               # Pico examples
│
├── k8s/                     # Kubernetes manifests
├── prometheus/              # Prometheus configuration
└── scripts/                 # Build scripts
```

### Code Quality

**Standards:**
- ✅ Go standard formatting (`gofmt`)
- ✅ Comprehensive error handling
- ✅ Thread-safe operations (`sync.RWMutex`)
- ✅ Comprehensive tests (60+ functions, 250+ cases)
- ✅ Documentation comments

**Best Practices:**
- ✅ Interface-based design
- ✅ Dependency injection
- ✅ Single responsibility principle
- ✅ DRY (Don't Repeat Yourself)
- ✅ Explicit error returns

---

## Summary

The Mystery Sui Singer SDK is built with a **microkernel architecture** that provides:

1. **Modularity**: Each blockchain is a plugin, easy to add/remove
2. **Security**: Production-grade cryptography with encrypted key storage
3. **Portability**: Single codebase, multiple platforms via conditional compilation
4. **Simplicity**: Easy-to-use API, like Adafruit libraries
5. **Extensibility**: Easy to add new chains, features, and transports
6. **Production-Ready**: Comprehensive testing, monitoring, and deployment

**Key Innovations:**
- ✅ Microkernel pattern for blockchain plugins
- ✅ Secure enclave pattern for key management
- ✅ Conditional compilation for multi-platform support
- ✅ JSON-RPC 2.0 for standardized communication
- ✅ Platform-optimized cryptography (libsodium vs pure Go)

**Result:**
A production-ready, multi-chain cryptographic signing library that works seamlessly across desktop, web, and MCU platforms while maintaining security, performance, and developer experience.

---

**Built with ❤️ using Go, TinyGo, libsodium, and microkernel architecture**





