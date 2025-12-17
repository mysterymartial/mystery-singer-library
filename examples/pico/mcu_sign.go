// +build tinygo

package main

import (
	"encoding/json"
	"machine"
	"time"
)

// MCU signer for Raspberry Pi Pico
// Supports Sui, Walrus, Seal, and 0G Chain via JSON-RPC

func main() {
	// Initialize UART
	uart := machine.UART0
	uart.Configure(machine.UARTConfig{
		BaudRate: 115200,
	})

	// Wait for serial connection
	time.Sleep(2 * time.Second)

	// Example: Sign Sui transaction
	signSuiTransaction(uart)

	// Example: Store on Walrus
	storeWalrus(uart)

	// Example: Sign 0G transaction
	sign0GTransaction(uart)

	// Example: Store on 0G DA
	store0G(uart)
}

func signSuiTransaction(uart *machine.UART) {
	req := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "sui.sign",
		"params": map[string]interface{}{
			"transaction": map[string]interface{}{
				"kind":      "transfer",
				"sender":    "0x123",
				"recipient": "0x456",
				"amount":    "1000000000",
			},
			"key_id": "key-1",
		},
	}

	sendJSONRPC(uart, req)
}

func storeWalrus(uart *machine.UART) {
	req := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "walrus.store",
		"params": map[string]interface{}{
			"data":         "SGVsbG8gV29ybGQ=",
			"content_type": "text/plain",
			"key_id":       "key-1",
		},
	}

	sendJSONRPC(uart, req)
}

func sign0GTransaction(uart *machine.UART) {
	req := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      3,
		"method":  "0g.sign",
		"params": map[string]interface{}{
			"transaction": map[string]interface{}{
				"to":        "0x123",
				"value":     "1000000000000000000",
				"data":      "0x",
				"nonce":     1,
				"gas_limit": 21000,
				"gas_price": "20000000000",
			},
			"key_id": "key-1",
		},
	}

	sendJSONRPC(uart, req)
}

func store0G(uart *machine.UART) {
	req := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      4,
		"method":  "0g.store",
		"params": map[string]interface{}{
			"blob": "SGVsbG8gV29ybGQ=",
			"ai_metadata": map[string]interface{}{
				"model":   "gpt-4",
				"prompt":  "Generate image",
				"version": "1.0",
			},
			"key_id": "key-1",
		},
	}

	sendJSONRPC(uart, req)
}

func sendJSONRPC(uart *machine.UART, req map[string]interface{}) {
	data, _ := json.Marshal(req)
	uart.Write(data)
	uart.Write([]byte("\n"))
}










