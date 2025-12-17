// +build !tinygo

package comm

import (
	"io"
	"os"
)

// initUART initializes UART for regular Go builds (for testing/desktop)
func (u *UARTTransport) initUART() error {
	// For non-TinyGo builds, use file-based or mock UART
	// This allows testing on desktop/CI environments
	
	// If reader/writer are already set (for testing), use them
	if u.reader != nil && u.writer != nil {
		return nil
	}

	// For desktop builds, try to open serial port if it exists
	// Otherwise, use stdin/stdout for testing
	if u.port != "" && u.port != "stdin" && u.port != "stdout" {
		// Try to open serial port (platform-specific)
		// For now, use stdin/stdout as fallback
		u.reader = os.Stdin
		u.writer = os.Stdout
	} else {
		// Use stdin/stdout for testing
		u.reader = os.Stdin
		u.writer = os.Stdout
	}

	return nil
}

// closeUART closes UART for regular Go builds
func (u *UARTTransport) closeUART() {
	// For file-based UART, close if it's a file
	if closer, ok := u.reader.(io.Closer); ok {
		closer.Close()
	}
	if closer, ok := u.writer.(io.Closer); ok {
		closer.Close()
	}
	u.reader = nil
	u.writer = nil
}

