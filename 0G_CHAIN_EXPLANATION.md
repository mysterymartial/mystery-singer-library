# 0G Chain Architecture Explanation

## What is 0G Chain?

**0G Chain** is an **AI-native modular blockchain** that combines:
- **Data Availability (DA)** layer for storing large datasets
- **On-chain AI** capabilities for AI model execution
- **Modular architecture** for scalability and flexibility

---

## How 0G Chain Works

### 1. **Modular Architecture**

0G Chain uses a **modular design** with separate layers:

```
┌─────────────────────────────────────────┐
│      Execution Layer (AI Models)        │
├─────────────────────────────────────────┤
│      Consensus Layer (Blockchain)       │
├─────────────────────────────────────────┤
│      Data Availability Layer (Storage)   │
└─────────────────────────────────────────┘
```

#### **Execution Layer**
- Runs AI models on-chain
- Executes smart contracts with AI capabilities
- Processes AI inference requests

#### **Consensus Layer**
- Validates transactions
- Maintains blockchain state
- Ensures network security

#### **Data Availability Layer**
- Stores large datasets (blobs)
- Provides content addressing (CID)
- Enables AI metadata storage

---

### 2. **Data Availability (DA) Layer**

The DA layer stores **blobs** (large data files) with:

- **Content Addressing**: Each blob gets a unique **CID** (Content Identifier)
- **AI Metadata**: Stores metadata about AI models, prompts, versions
- **Retrieval**: Blobs can be queried by CID

**Example Flow:**
```
1. Upload blob → Get CID
2. Store AI metadata (model, prompt, version)
3. Query by CID → Retrieve blob + metadata
```

---

### 3. **Transaction Flow**

#### **Signing Transactions**
1. Build transaction (to, value, data, nonce, gas)
2. Sign with Ed25519 private key
3. Get signature

#### **Broadcasting Transactions**
1. Send signed transaction to 0G Chain RPC
2. Network validates and includes in block
3. Get transaction hash

**JSON-RPC Method:**
```json
{
  "jsonrpc": "2.0",
  "method": "0g_sendRawTransaction",
  "params": [{
    "transaction": {...},
    "signature": "0x..."
  }]
}
```

---

### 4. **Storage Flow**

#### **Storing Blobs**
1. Upload blob data (base64 encoded)
2. Include AI metadata (model, prompt, version)
3. Get CID (Content Identifier)

**JSON-RPC Method:**
```json
{
  "jsonrpc": "2.0",
  "method": "0g_storeBlob",
  "params": {
    "blob": "base64_encoded_data",
    "ai_metadata": {
      "model": "gpt-4",
      "prompt": "Generate image",
      "version": "1.0"
    }
  }
}
```

#### **Querying Blobs**
1. Query by CID
2. Optionally include metadata
3. Get blob data + AI metadata

**JSON-RPC Method:**
```json
{
  "jsonrpc": "2.0",
  "method": "0g_queryBlob",
  "params": {
    "cid": "Qm...",
    "include_metadata": true
  }
}
```

---

### 5. **AI-Native Features**

0G Chain is designed for **AI applications**:

- **AI Model Storage**: Store AI models on-chain
- **AI Metadata**: Track model versions, prompts, parameters
- **On-Chain Inference**: Execute AI models on-chain
- **Data Provenance**: Track data sources and transformations

---

### 6. **Communication Protocol**

0G Chain uses **JSON-RPC 2.0** for all communication:

- **RPC Endpoint**: `https://rpc.0g.ai`
- **Storage Endpoint**: `https://storage.0g.ai`
- **Protocol**: JSON-RPC 2.0 specification

**Why JSON-RPC?**
- Simple and lightweight
- Works on both web and MCU
- Standard protocol
- Easy to implement

---

### 7. **TinyGo Compatibility**

For **MCU builds** (TinyGo), we use **direct JSON-RPC calls** instead of SDK:

**Web/Desktop:**
- Uses 0G Chain SDK (`github.com/0g-ai/0g-chain-sdk`)
- Uses 0G Storage SDK (`github.com/0g-ai/0g-storage-client`)

**MCU (TinyGo):**
- Uses direct HTTP/JSON-RPC calls
- Avoids SDK compatibility issues
- Same protocol, different implementation

**Conditional Compilation:**
```go
// client_web.go - Uses SDK
// +build !tinygo

// client_mcu.go - Uses JSON-RPC
// +build tinygo
```

---

## Summary

**0G Chain** is a modular, AI-native blockchain that:
1. **Stores data** in a Data Availability layer (blobs with CIDs)
2. **Executes AI** on-chain with metadata tracking
3. **Uses JSON-RPC** for all communication
4. **Supports both** web and MCU platforms
5. **Provides** AI-native features for AI applications

The architecture is designed to be:
- **Scalable**: Modular design allows independent scaling
- **AI-Focused**: Built for AI applications from the ground up
- **Compatible**: Works on web, desktop, and MCU platforms
- **Standard**: Uses JSON-RPC 2.0 for interoperability








