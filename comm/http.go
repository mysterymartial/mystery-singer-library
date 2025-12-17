package comm

import (
	"fmt"
	"io"
	"net/http"
	"sync"
)

// HTTPTransport implements HTTP transport
type HTTPTransport struct {
	port     int
	server   *http.Server
	handler  func([]byte) ([]byte, error)
	mu       sync.RWMutex
	started  bool
}

// NewHTTPTransport creates a new HTTP transport
func NewHTTPTransport(port int, handler func([]byte) ([]byte, error)) *HTTPTransport {
	return &HTTPTransport{
		port:    port,
		handler: handler,
	}
}

// Start starts the HTTP transport
func (h *HTTPTransport) Start() error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.started {
		return fmt.Errorf("HTTP transport already started")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", h.handleRequest)

	h.server = &http.Server{
		Addr:    fmt.Sprintf(":%d", h.port),
		Handler: mux,
	}

	go func() {
		if err := h.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("HTTP transport error: %v\n", err)
		}
	}()

	h.started = true
	return nil
}

// Stop stops the HTTP transport
func (h *HTTPTransport) Stop() error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if !h.started {
		return fmt.Errorf("HTTP transport not started")
	}

	if h.server != nil {
		if err := h.server.Close(); err != nil {
			return err
		}
	}

	h.started = false
	return nil
}

// Send sends data (not applicable for HTTP)
func (h *HTTPTransport) Send(data []byte) error {
	return fmt.Errorf("Send not supported for HTTP transport")
}

// Receive receives data (not applicable for HTTP)
func (h *HTTPTransport) Receive() ([]byte, error) {
	return nil, fmt.Errorf("Receive not supported for HTTP transport")
}

// IsConnected returns connection status
func (h *HTTPTransport) IsConnected() bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.started
}

// handleRequest handles HTTP requests
func (h *HTTPTransport) handleRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read body", http.StatusBadRequest)
		return
	}

	response, err := h.handler(body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(response)
}



