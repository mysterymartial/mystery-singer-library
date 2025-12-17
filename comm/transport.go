package comm

import (
	"fmt"
	"sync"
)

// TransportManager manages multiple transports
type TransportManager struct {
	transports map[string]Transport
	mu         sync.RWMutex
}

// NewTransportManager creates a new transport manager
func NewTransportManager() *TransportManager {
	return &TransportManager{
		transports: make(map[string]Transport),
	}
}

// RegisterTransport registers a transport
func (tm *TransportManager) RegisterTransport(name string, transport Transport) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	tm.transports[name] = transport
}

// GetTransport retrieves a transport by name
func (tm *TransportManager) GetTransport(name string) (Transport, error) {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	transport, exists := tm.transports[name]
	if !exists {
		return nil, fmt.Errorf("transport %s not found", name)
	}

	return transport, nil
}

// StartAll starts all transports
func (tm *TransportManager) StartAll() error {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	for name, transport := range tm.transports {
		if err := transport.Start(); err != nil {
			return fmt.Errorf("failed to start transport %s: %w", name, err)
		}
	}

	return nil
}

// StopAll stops all transports
func (tm *TransportManager) StopAll() error {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	var errs []error
	for name, transport := range tm.transports {
		if err := transport.Stop(); err != nil {
			errs = append(errs, fmt.Errorf("failed to stop transport %s: %w", name, err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("errors stopping transports: %v", errs)
	}

	return nil
}

