// +build tinygo

package comm

import (
	"machine"
)

// initUART initializes UART for TinyGo builds
func (u *UARTTransport) initUART() error {
	// Select UART based on port name
	var uart *machine.UART
	switch u.port {
	case "UART0", "uart0", "0":
		uart = machine.UART0
	case "UART1", "uart1", "1":
		uart = machine.UART1
	case "UART2", "uart2", "2":
		uart = machine.UART2
	default:
		// Default to UART0
		uart = machine.UART0
	}

	// Configure UART
	uart.Configure(machine.UARTConfig{
		BaudRate: uint32(u.baudRate),
	})

	// Set reader and writer
	u.reader = uart
	u.writer = uart

	return nil
}

// closeUART closes UART for TinyGo builds
func (u *UARTTransport) closeUART() {
	// TinyGo UART doesn't need explicit closing
	u.reader = nil
	u.writer = nil
}








