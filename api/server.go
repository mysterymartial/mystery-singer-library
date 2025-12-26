package api

import (
	"context"
	"fmt"
	_ "log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/config"
	"github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
	og "github.com/mystery-singer/sui-walrus-seal-0g-signer/plugins/0g"
	"github.com/mystery-singer/sui-walrus-seal-0g-signer/plugins/ethereum"
	"github.com/mystery-singer/sui-walrus-seal-0g-signer/plugins/seal"
	"github.com/mystery-singer/sui-walrus-seal-0g-signer/plugins/solana"
	"github.com/mystery-singer/sui-walrus-seal-0g-signer/plugins/sui"
	"github.com/mystery-singer/sui-walrus-seal-0g-signer/plugins/walrus"
	"github.com/mystery-singer/sui-walrus-seal-0g-signer/plugins/xdc"
)

// Server represents the API server
type Server struct {
	kernel   *core.Kernel
	http     *http.Server
	port     int
	handlers *Handlers
}

// NewServer creates a new API server
func NewServer(port int, keystorePath, keystorePassword string, encryptKeys bool) (*Server, error) {
	// Create kernel
	kernel, err := core.NewKernel(keystorePath, keystorePassword, encryptKeys)
	if err != nil {
		return nil, fmt.Errorf("failed to create kernel: %w", err)
	}

	// Register plugins
	if err := registerPlugins(kernel); err != nil {
		return nil, fmt.Errorf("failed to register plugins: %w", err)
	}

	// Start kernel
	if err := kernel.Start(); err != nil {
		return nil, fmt.Errorf("failed to start kernel: %w", err)
	}

	// Create handlers
	handlers := NewHandlers(kernel)

	// Create HTTP server
	mux := http.NewServeMux()
	setupRoutes(mux, handlers)

	// Wrap mux with hardened middleware (keeps existing route structure unchanged).
	// Order matters: Recovery should be outermost, then security headers, then auth, etc.
	h := Chain(
		RecoveryMiddleware,
		SecurityHeadersMiddleware,
		RequestIDMiddleware,
		CORSMiddleware,
		RateLimitMiddleware,
		APIKeyAuthMiddleware,
		MaxBodyBytesMiddleware(getMaxBodyBytes()), // default 1MB
		TimeoutMiddleware(20*time.Second),
		AuditMiddleware,
		LoggingMiddleware,
	)(mux)

	// Production-ready server configuration
	server := &Server{
		kernel:   kernel,
		port:     port,
		handlers: handlers,
		http: &http.Server{
			Addr:              fmt.Sprintf(":%d", port),
			Handler:           h,
			ReadTimeout:       15 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       60 * time.Second,
			ReadHeaderTimeout: 10 * time.Second,
			MaxHeaderBytes:    1 << 20, // 1MB max header size
			// ErrorLog is set to nil to use default logger
			// SetConnState can be added for connection tracking if needed
		},
	}

	return server, nil
}

// registerPlugins registers all plugins with the kernel
func registerPlugins(kernel *core.Kernel) error {
	// Register Sui plugin with configuration
	suiPlugin := sui.NewPlugin()
	suiConfig := map[string]interface{}{
		"rpc_url": config.GetRPCURL("sui", "https://fullnode.mainnet.sui.io:443", "https://fullnode.testnet.sui.io:443"),
	}
	kernel.SetConfig("sui", suiConfig)
	if err := kernel.RegisterPlugin(suiPlugin); err != nil {
		return fmt.Errorf("failed to register Sui plugin: %w", err)
	}

	// Register Walrus plugin with configuration
	walrusPlugin := walrus.NewPlugin()
	walrusConfig := map[string]interface{}{
		"rpc_url": config.GetRPCURL("walrus", "https://walrus.sui.io", "https://walrus.testnet.sui.io"),
	}
	kernel.SetConfig("walrus", walrusConfig)
	if err := kernel.RegisterPlugin(walrusPlugin); err != nil {
		return fmt.Errorf("failed to register Walrus plugin: %w", err)
	}

	// Register Seal plugin with configuration
	sealPlugin := seal.NewPlugin()
	sealConfig := map[string]interface{}{
		"rpc_url": config.GetRPCURL("seal", "https://seal.sui.io", "https://seal.testnet.sui.io"),
	}
	kernel.SetConfig("seal", sealConfig)
	if err := kernel.RegisterPlugin(sealPlugin); err != nil {
		return fmt.Errorf("failed to register Seal plugin: %w", err)
	}

	// Register 0G plugin with configuration
	ogPlugin := og.NewPlugin()
	ogConfig := map[string]interface{}{
		"rpc_url":     config.GetRPCURL("og", "https://rpc.0g.ai", "https://rpc.testnet.0g.ai"),
		"storage_url": config.GetStorageURL("og", "https://storage.0g.ai", "https://storage.testnet.0g.ai"),
	}
	kernel.SetConfig("0g", ogConfig)
	if err := kernel.RegisterPlugin(ogPlugin); err != nil {
		return fmt.Errorf("failed to register 0G plugin: %w", err)
	}

	// Register XDC plugin with configuration
	xdcPlugin := xdc.NewPlugin()
	xdcConfig := map[string]interface{}{
		"rpc_url": config.GetRPCURL("xdc", "https://rpc.xinfin.network", "https://rpc.apothem.network"),
	}
	kernel.SetConfig("xdc", xdcConfig)
	if err := kernel.RegisterPlugin(xdcPlugin); err != nil {
		return fmt.Errorf("failed to register XDC plugin: %w", err)
	}

	// Register Solana plugin with configuration
	solanaPlugin := solana.NewPlugin()
	solanaConfig := map[string]interface{}{
		"rpc_url": config.GetRPCURL("solana", "https://api.mainnet-beta.solana.com", "https://api.testnet.solana.com"),
	}
	kernel.SetConfig("solana", solanaConfig)
	if err := kernel.RegisterPlugin(solanaPlugin); err != nil {
		return fmt.Errorf("failed to register Solana plugin: %w", err)
	}

	// Register Ethereum plugin with configuration
	ethPlugin := ethereum.NewPlugin()
	ethConfig := map[string]interface{}{
		"rpc_url": config.GetRPCURL("ethereum", "https://cloudflare-eth.com", "https://rpc.ankr.com/eth_sepolia"),
	}
	kernel.SetConfig("ethereum", ethConfig)
	if err := kernel.RegisterPlugin(ethPlugin); err != nil {
		return fmt.Errorf("failed to register Ethereum plugin: %w", err)
	}

	return nil
}

// setupRoutes sets up HTTP routes
func setupRoutes(mux *http.ServeMux, handlers *Handlers) {
	// Health check (liveness)
	mux.HandleFunc("/health", handlers.Health)
	// Readiness check
	mux.HandleFunc("/ready", handlers.Readiness)

	// Metrics
	mux.HandleFunc("/metrics", handlers.Metrics)

	// API v1 routes
	apiV1 := http.NewServeMux()

	// Sui routes
	apiV1.HandleFunc("/sui/sign", handlers.SignSuiTransaction)
	apiV1.HandleFunc("/sui/broadcast", handlers.BroadcastSuiTransaction)
	apiV1.HandleFunc("/sui/query", handlers.QuerySui)
	apiV1.HandleFunc("/sui/transaction", handlers.GetSuiTransaction)
	apiV1.HandleFunc("/sui/transactions", handlers.GetSuiTransactions)
	apiV1.HandleFunc("/sui/balance", handlers.GetSuiBalance)
	apiV1.HandleFunc("/sui/objects", handlers.GetSuiOwnedObjects)

	// Walrus routes
	apiV1.HandleFunc("/walrus/store", handlers.StoreWalrus)
	apiV1.HandleFunc("/walrus/retrieve", handlers.RetrieveWalrus)
	apiV1.HandleFunc("/walrus/query", handlers.QueryWalrus)
	apiV1.HandleFunc("/walrus/list", handlers.ListWalrus)
	apiV1.HandleFunc("/walrus/update", handlers.UpdateWalrus)
	apiV1.HandleFunc("/walrus/delete", handlers.DeleteWalrus)
	apiV1.HandleFunc("/walrus/batch", handlers.BatchWalrus)

	// Seal routes
	apiV1.HandleFunc("/seal/attest", handlers.AttestSeal)
	apiV1.HandleFunc("/seal/verify", handlers.VerifySeal)
	apiV1.HandleFunc("/seal/query", handlers.QuerySeal)
	apiV1.HandleFunc("/seal/revoke", handlers.RevokeSeal)
	apiV1.HandleFunc("/seal/history", handlers.HistorySeal)
	apiV1.HandleFunc("/seal/batch", handlers.BatchSeal)
	apiV1.HandleFunc("/seal/link", handlers.LinkSeal)

	// 0G routes
	apiV1.HandleFunc("/0g/sign", handlers.Sign0GTransaction)
	apiV1.HandleFunc("/0g/broadcast", handlers.Broadcast0GTransaction)
	apiV1.HandleFunc("/0g/store", handlers.Store0G)
	apiV1.HandleFunc("/0g/query", handlers.Query0G)

	// XDC routes
	apiV1.HandleFunc("/xdc/sign", handlers.SignXDCTransaction)
	apiV1.HandleFunc("/xdc/broadcast", handlers.BroadcastXDCTransaction)
	apiV1.HandleFunc("/xdc/balance", handlers.GetXDCBalance)
	apiV1.HandleFunc("/xdc/nonce", handlers.GetXDCTransactionCount)
	apiV1.HandleFunc("/xdc/receipt", handlers.GetXDCTransactionReceipt)

	// Solana routes
	apiV1.HandleFunc("/solana/sign", handlers.SignSolanaTransaction)
	apiV1.HandleFunc("/solana/broadcast", handlers.BroadcastSolanaTransaction)
	apiV1.HandleFunc("/solana/balance", handlers.GetSolanaBalance)
	apiV1.HandleFunc("/solana/transaction", handlers.GetSolanaTransaction)
	apiV1.HandleFunc("/solana/blockhash", handlers.GetSolanaLatestBlockhash)

	// Ethereum routes
	apiV1.HandleFunc("/ethereum/sign", handlers.SignEthereumTransaction)
	apiV1.HandleFunc("/ethereum/broadcast", handlers.BroadcastEthereumTransaction)
	apiV1.HandleFunc("/ethereum/balance", handlers.GetEthereumBalance)
	apiV1.HandleFunc("/ethereum/nonce", handlers.GetEthereumTransactionCount)
	apiV1.HandleFunc("/ethereum/receipt", handlers.GetEthereumTransactionReceipt)

	// JSON-RPC endpoint
	apiV1.HandleFunc("/jrpc", handlers.HandleJSONRPC)

	// Keystore routes
	apiV1.HandleFunc("/keystore/import", handlers.ImportKey)
	apiV1.HandleFunc("/keystore/generate", handlers.GenerateKey)
	apiV1.HandleFunc("/keystore/list", handlers.ListKeys)
	apiV1.HandleFunc("/keystore/get", handlers.GetKey)
	apiV1.HandleFunc("/keystore/delete", handlers.DeleteKey)

	// Hardware wallet routes (proxy for MCU)
	apiV1.HandleFunc("/hardware/sign", handlers.HardwareSign)

	// Zero-knowledge login routes
	apiV1.HandleFunc("/zk/challenge", handlers.ZKChallenge)
	apiV1.HandleFunc("/zk/login", handlers.ZKLogin)

	// Wallet creation routes
	apiV1.HandleFunc("/wallet/seed-phrase/import", handlers.ImportSeedPhrase)
	apiV1.HandleFunc("/wallet/zk/create", handlers.ZKWalletCreate)
	apiV1.HandleFunc("/wallet/google/login", handlers.GoogleLogin)

	mux.Handle("/api/v1/", http.StripPrefix("/api/v1", apiV1))
}

// Start starts the server
func (s *Server) Start() error {
	core.Info("Starting server", map[string]interface{}{
		"port": s.port,
	})

	go func() {
		if err := s.http.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			core.Error("Server error", map[string]interface{}{
				"error": err.Error(),
			})
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	core.Info("Shutting down server")

	// Shutdown gracefully
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := s.http.Shutdown(ctx); err != nil {
		return fmt.Errorf("server shutdown error: %w", err)
	}

	// Stop kernel
	if err := s.kernel.Stop(); err != nil {
		return fmt.Errorf("kernel stop error: %w", err)
	}

	core.Info("Server stopped")
	return nil
}

// Stop stops the server
func (s *Server) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := s.http.Shutdown(ctx); err != nil {
		return err
	}

	return s.kernel.Stop()
}
