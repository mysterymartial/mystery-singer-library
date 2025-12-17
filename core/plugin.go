package core

import (
	"encoding/json"
	"fmt"
	"sync"
)

// PluginRegistry manages all plugins
type PluginRegistry struct {
	plugins map[string]Plugin
	mu      sync.RWMutex
}

// NewPluginRegistry creates a new plugin registry
func NewPluginRegistry() *PluginRegistry {
	return &PluginRegistry{
		plugins: make(map[string]Plugin),
	}
}

// RegisterPlugin registers a plugin
func (r *PluginRegistry) RegisterPlugin(plugin Plugin) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	name := plugin.Name()
	if _, exists := r.plugins[name]; exists {
		return fmt.Errorf("plugin %s already registered", name)
	}

	r.plugins[name] = plugin
	return nil
}

// GetPlugin retrieves a plugin by name
func (r *PluginRegistry) GetPlugin(name string) (Plugin, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	plugin, exists := r.plugins[name]
	if !exists {
		return nil, fmt.Errorf("plugin %s not found", name)
	}

	return plugin, nil
}

// ListPlugins returns all registered plugin names
func (r *PluginRegistry) ListPlugins() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.plugins))
	for name := range r.plugins {
		names = append(names, name)
	}
	return names
}

// InitializePlugin initializes a plugin with config
func (r *PluginRegistry) InitializePlugin(name string, config map[string]interface{}) error {
	plugin, err := r.GetPlugin(name)
	if err != nil {
		return err
	}

	return plugin.Initialize(config)
}

// ShutdownPlugin shuts down a plugin
func (r *PluginRegistry) ShutdownPlugin(name string) error {
	plugin, err := r.GetPlugin(name)
	if err != nil {
		return err
	}

	return plugin.Shutdown()
}

// ShutdownAll shuts down all plugins
func (r *PluginRegistry) ShutdownAll() error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var errs []error
	for name, plugin := range r.plugins {
		if err := plugin.Shutdown(); err != nil {
			errs = append(errs, fmt.Errorf("plugin %s: %w", name, err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("errors shutting down plugins: %v", errs)
	}

	return nil
}

// HandleMethod routes a method call to the appropriate plugin
func (r *PluginRegistry) HandleMethod(method string, params json.RawMessage) (json.RawMessage, error) {
	// Parse method format: "plugin.method"
	var pluginName string
	for i, char := range method {
		if char == '.' {
			pluginName = method[:i]
			break
		}
	}

	if pluginName == "" {
		return nil, fmt.Errorf("invalid method format: %s (expected plugin.method)", method)
	}

	plugin, err := r.GetPlugin(pluginName)
	if err != nil {
		return nil, err
	}

	return plugin.HandleMethod(method, params)
}










