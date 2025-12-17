package core

import (
	"fmt"
	_ "log"
	"sync"
	"time"
)

// Kernel is the microkernel that manages plugins and core services
type Kernel struct {
	registry *PluginRegistry
	enclave  *SecureEnclave
	metrics  *Metrics
	mu       sync.RWMutex
	started  bool
	config   map[string]interface{}
}

// NewKernel creates a new microkernel instance
func NewKernel(keystorePath, keystorePassword string, encryptKeys bool) (*Kernel, error) {
	enclave, err := NewSecureEnclave(keystorePath, keystorePassword, encryptKeys)
	if err != nil {
		return nil, fmt.Errorf("failed to create secure enclave: %w", err)
	}

	return &Kernel{
		registry: NewPluginRegistry(),
		enclave:  enclave,
		metrics:  &Metrics{},
		config:   make(map[string]interface{}),
	}, nil
}

// RegisterPlugin registers a plugin with the kernel
func (k *Kernel) RegisterPlugin(plugin Plugin) error {
	if err := k.registry.RegisterPlugin(plugin); err != nil {
		return fmt.Errorf("failed to register plugin: %w", err)
	}

	// If the plugin is kernel-aware, inject the kernel reference
	type kernelAware interface{ SetKernel(*Kernel) }
	if ka, ok := any(plugin).(kernelAware); ok {
		ka.SetKernel(k)
	}

	// Initialize plugin if kernel is already started
	if k.started {
		config := k.getPluginConfig(plugin.Name())
		if err := plugin.Initialize(config); err != nil {
			return fmt.Errorf("failed to initialize plugin %s: %w", plugin.Name(), err)
		}
	}

	return nil
}

// Start starts the kernel and initializes all plugins
func (k *Kernel) Start() error {
	// We must not hold k.mu while calling plugin.Initialize(), otherwise we can deadlock
	// (k.getPluginConfig uses k.mu.RLock).
	k.mu.Lock()
	if k.started {
		k.mu.Unlock()
		return fmt.Errorf("kernel already started")
	}
	k.started = true
	k.mu.Unlock()

	// Initialize all plugins
	plugins := k.registry.ListPlugins()
	for _, name := range plugins {
		plugin, err := k.registry.GetPlugin(name)
		if err != nil {
			return fmt.Errorf("failed to get plugin %s: %w", name, err)
		}

		config := k.getPluginConfig(name)
		if err := plugin.Initialize(config); err != nil {
			return fmt.Errorf("failed to initialize plugin %s: %w", name, err)
		}

		Info("Plugin initialized", map[string]interface{}{
			"plugin": name,
		})
	}

	Info("Kernel started successfully")
	return nil
}

// Stop stops the kernel and shuts down all plugins
func (k *Kernel) Stop() error {
	k.mu.Lock()
	defer k.mu.Unlock()

	if !k.started {
		return fmt.Errorf("kernel not started")
	}

	// Shutdown all plugins
	if err := k.registry.ShutdownAll(); err != nil {
		return fmt.Errorf("failed to shutdown plugins: %w", err)
	}

	k.started = false
	Info("Kernel stopped")
	return nil
}

// HandleJSONRPC handles a JSON-RPC 2.0 request
func (k *Kernel) HandleJSONRPC(req *JSONRPCRequest) (*JSONRPCResponse, error) {
	start := time.Now()

	// Validate JSON-RPC version
	if req.JSONRPC != "2.0" {
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &ErrorResponse{
				Code:    -32600,
				Message: "Invalid Request",
			},
		}, nil
	}

	// Extract chain and method from request method (e.g., "sui.sign" -> chain="sui", method="sign")
	chain, method := extractChainAndMethod(req.Method)

	// Route to plugin
	result, err := k.registry.HandleMethod(req.Method, req.Params)
	if err != nil {
		k.mu.Lock()
		k.metrics.ErrorsTotal++
		k.mu.Unlock()

		// Record error in Prometheus
		RecordError(chain, method, "internal_error")

		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &ErrorResponse{
				Code:    -32603,
				Message: "Internal error",
				Data:    err.Error(),
			},
		}, nil
	}

	// Update metrics
	duration := time.Since(start)
	durationSeconds := duration.Seconds()
	k.mu.Lock()
	k.metrics.TransactionsTotal++
	k.metrics.TransactionDuration = duration
	k.mu.Unlock()

	// Record transaction in Prometheus
	RecordTransaction(chain, method, durationSeconds)

	return &JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result:  result,
	}, nil
}

// GetEnclave returns the secure enclave
func (k *Kernel) GetEnclave() *SecureEnclave {
	return k.enclave
}

// GetMetrics returns current metrics
func (k *Kernel) GetMetrics() *Metrics {
	k.mu.RLock()
	defer k.mu.RUnlock()

	return &Metrics{
		TransactionsTotal:   k.metrics.TransactionsTotal,
		TransactionDuration: k.metrics.TransactionDuration,
		ErrorsTotal:         k.metrics.ErrorsTotal,
		RateLimitHits:       k.metrics.RateLimitHits,
		KeystoreOperations:  k.metrics.KeystoreOperations,
	}
}

// SetConfig sets kernel configuration
func (k *Kernel) SetConfig(key string, value interface{}) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.config[key] = value
}

// getPluginConfig retrieves configuration for a plugin
func (k *Kernel) getPluginConfig(pluginName string) map[string]interface{} {
	k.mu.RLock()
	defer k.mu.RUnlock()

	// Extract plugin-specific config
	config := make(map[string]interface{})

	// Add global config
	for k, v := range k.config {
		config[k] = v
	}

	// Add plugin-specific config if exists
	if pluginConfig, ok := k.config[pluginName].(map[string]interface{}); ok {
		for k, v := range pluginConfig {
			config[k] = v
		}
	}

	return config
}

// ListPlugins returns all registered plugin names
func (k *Kernel) ListPlugins() []string {
	return k.registry.ListPlugins()
}

// extractChainAndMethod extracts chain and method from a JSON-RPC method name
// e.g., "sui.sign" -> chain="sui", method="sign"
// e.g., "walrus.store" -> chain="walrus", method="store"
func extractChainAndMethod(method string) (chain, methodName string) {
	for i, char := range method {
		if char == '.' {
			chain = method[:i]
			methodName = method[i+1:]
			return
		}
	}
	// If no dot found, use "unknown" as chain
	return "unknown", method
}
