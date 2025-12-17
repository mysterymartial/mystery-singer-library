package comm

import (
	"bytes"
	"fmt"
	"io"
	"sync"
)

// UARTTransport implements UART transport for MCU
type UARTTransport struct {
	port      string
	baudRate  int
	handler   func([]byte) ([]byte, error)
	mu        sync.RWMutex
	started   bool
	connected bool
	reader    io.Reader
	writer    io.Writer
	buffer    *bytes.Buffer
}

// NewUARTTransport creates a new UART transport
func NewUARTTransport(port string, baudRate int, handler func([]byte) ([]byte, error)) *UARTTransport {
	return &UARTTransport{
		port:     port,
		baudRate: baudRate,
		handler:  handler,
		buffer:   bytes.NewBuffer(nil),
	}
}

// SetIO sets the reader and writer for UART (for testing or custom implementations)
func (u *UARTTransport) SetIO(reader io.Reader, writer io.Writer) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.reader = reader
	u.writer = writer
}

// Start starts the UART transport
func (u *UARTTransport) Start() error {
	u.mu.Lock()
	defer u.mu.Unlock()

	if u.started {
		return fmt.Errorf("UART transport already started")
	}

	// Initialize UART based on build tags
	if err := u.initUART(); err != nil {
		return fmt.Errorf("failed to initialize UART: %w", err)
	}

	u.started = true
	u.connected = true

	return nil
}

// Stop stops the UART transport
func (u *UARTTransport) Stop() error {
	u.mu.Lock()
	defer u.mu.Unlock()

	if !u.started {
		return fmt.Errorf("UART transport not started")
	}

	u.started = false
	u.connected = false

	// Close UART if needed (platform-specific)
	u.closeUART()

	return nil
}

// Send sends data over UART
func (u *UARTTransport) Send(data []byte) error {
	u.mu.RLock()
	defer u.mu.RUnlock()

	if !u.connected {
		return fmt.Errorf("UART not connected")
	}

	if u.writer == nil {
		return fmt.Errorf("UART writer not initialized")
	}

	// Write data to UART
	if _, err := u.writer.Write(data); err != nil {
		return fmt.Errorf("failed to write to UART: %w", err)
	}

	// Write newline for JSON-RPC message delimiter
	if _, err := u.writer.Write([]byte("\n")); err != nil {
		return fmt.Errorf("failed to write delimiter: %w", err)
	}

	return nil
}

// Receive receives data from UART
func (u *UARTTransport) Receive() ([]byte, error) {
	u.mu.RLock()
	defer u.mu.RUnlock()

	if !u.connected {
		return nil, fmt.Errorf("UART not connected")
	}

	if u.reader == nil {
		return nil, fmt.Errorf("UART reader not initialized")
	}

	// Read until newline (JSON-RPC message delimiter)
	var line []byte
	buf := make([]byte, 1)
	for {
		n, err := u.reader.Read(buf)
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, fmt.Errorf("failed to read from UART: %w", err)
		}
		if n == 0 {
			break
		}
		if buf[0] == '\n' {
			break
		}
		line = append(line, buf[0])
	}

	if len(line) == 0 {
		return nil, nil
	}

	return line, nil
}

// IsConnected returns connection status
func (u *UARTTransport) IsConnected() bool {
	u.mu.RLock()
	defer u.mu.RUnlock()
	return u.connected
}



