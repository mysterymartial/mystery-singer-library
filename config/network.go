package config

import (
	"os"
	"strings"
)

// Network represents the blockchain network type
type Network string

const (
	NetworkMainnet Network = "mainnet"
	NetworkTestnet Network = "testnet"
)

// GetNetwork returns the current network from environment variable
// Defaults to mainnet if not set
func GetNetwork() Network {
	network := strings.ToLower(os.Getenv("NETWORK"))
	if network == string(NetworkTestnet) {
		return NetworkTestnet
	}
	return NetworkMainnet
}

// GetRPCURL returns the RPC URL based on network and environment variable
// Format: {CHAIN}_RPC_URL or {CHAIN}_MAINNET_RPC_URL / {CHAIN}_TESTNET_RPC_URL
func GetRPCURL(chainName string, mainnetDefault, testnetDefault string) string {
	network := GetNetwork()
	
	// Try network-specific env var first (e.g., SUI_MAINNET_RPC_URL, SUI_TESTNET_RPC_URL)
	networkSpecificKey := strings.ToUpper(chainName) + "_" + strings.ToUpper(string(network)) + "_RPC_URL"
	if url := os.Getenv(networkSpecificKey); url != "" {
		return url
	}
	
	// Try generic env var (e.g., SUI_RPC_URL)
	genericKey := strings.ToUpper(chainName) + "_RPC_URL"
	if url := os.Getenv(genericKey); url != "" {
		return url
	}
	
	// Return default based on network
	if network == NetworkTestnet {
		return testnetDefault
	}
	return mainnetDefault
}

// GetStorageURL returns the storage URL based on network and environment variable
// For 0G storage, uses OG_STORAGE_URL or OG_STORAGE_TESTNET_RPC_URL
func GetStorageURL(chainName string, mainnetDefault, testnetDefault string) string {
	network := GetNetwork()
	
	// Try network-specific env var first (e.g., OG_STORAGE_MAINNET_RPC_URL, OG_STORAGE_TESTNET_RPC_URL)
	networkSpecificKey := strings.ToUpper(chainName) + "_STORAGE_" + strings.ToUpper(string(network)) + "_RPC_URL"
	if url := os.Getenv(networkSpecificKey); url != "" {
		return url
	}
	
	// Try generic storage env var (e.g., OG_STORAGE_URL)
	genericKey := strings.ToUpper(chainName) + "_STORAGE_URL"
	if url := os.Getenv(genericKey); url != "" {
		return url
	}
	
	// Return default based on network
	if network == NetworkTestnet {
		return testnetDefault
	}
	return mainnetDefault
}

// GetEnv gets environment variable or returns default
func GetEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

