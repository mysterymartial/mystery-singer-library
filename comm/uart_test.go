package comm

import (
	"bytes"
	"testing"
)

func TestUARTTransport(t *testing.T) {
	// Create a mock handler
	handler := func(data []byte) ([]byte, error) {
		// Echo handler for testing
		return data, nil
	}

	// Create UART transport
	uart := NewUARTTransport("test", 115200, handler)

	// Create mock reader and writer
	reader := bytes.NewBuffer(nil)
	writer := bytes.NewBuffer(nil)
	uart.SetIO(reader, writer)

	// Test Start
	if err := uart.Start(); err != nil {
		t.Fatalf("Failed to start UART: %v", err)
	}

	if !uart.IsConnected() {
		t.Error("UART should be connected after Start")
	}

	// Test Send
	testData := []byte("test message")
	if err := uart.Send(testData); err != nil {
		t.Fatalf("Failed to send data: %v", err)
	}

	// Verify data was written (including newline)
	written := writer.Bytes()
	expected := append(testData, '\n')
	if !bytes.Equal(written, expected) {
		t.Errorf("Expected %q, got %q", expected, written)
	}

	// Test Receive
	reader.Write([]byte("response\n"))
	received, err := uart.Receive()
	if err != nil {
		t.Fatalf("Failed to receive data: %v", err)
	}

	if !bytes.Equal(received, []byte("response")) {
		t.Errorf("Expected %q, got %q", []byte("response"), received)
	}

	// Test Stop
	if err := uart.Stop(); err != nil {
		t.Fatalf("Failed to stop UART: %v", err)
	}

	if uart.IsConnected() {
		t.Error("UART should not be connected after Stop")
	}
}

func TestUARTTransportNotConnected(t *testing.T) {
	handler := func(data []byte) ([]byte, error) {
		return data, nil
	}

	uart := NewUARTTransport("test", 115200, handler)

	// Test Send without starting
	err := uart.Send([]byte("test"))
	if err == nil {
		t.Error("Expected error when sending without connection")
	}

	// Test Receive without starting
	_, err = uart.Receive()
	if err == nil {
		t.Error("Expected error when receiving without connection")
	}
}

func TestUARTTransportDoubleStart(t *testing.T) {
	handler := func(data []byte) ([]byte, error) {
		return data, nil
	}

	uart := NewUARTTransport("test", 115200, handler)
	reader := bytes.NewBuffer(nil)
	writer := bytes.NewBuffer(nil)
	uart.SetIO(reader, writer)

	if err := uart.Start(); err != nil {
		t.Fatalf("Failed to start UART: %v", err)
	}

	// Try to start again
	err := uart.Start()
	if err == nil {
		t.Error("Expected error when starting UART twice")
	}
}

func TestUARTTransportStopWithoutStart(t *testing.T) {
	handler := func(data []byte) ([]byte, error) {
		return data, nil
	}

	uart := NewUARTTransport("test", 115200, handler)

	// Try to stop without starting
	err := uart.Stop()
	if err == nil {
		t.Error("Expected error when stopping UART without starting")
	}
}








