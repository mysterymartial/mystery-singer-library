package ethereum

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/big"
)

// RLPEncode encodes a value using RLP (Recursive Length Prefix) encoding.
// This matches the simplified encoder used by the existing XDC plugin.
func RLPEncode(value interface{}) ([]byte, error) {
	switch v := value.(type) {
	case []byte:
		return encodeBytes(v), nil
	case string:
		return encodeBytes([]byte(v)), nil
	case uint64:
		return encodeUint64(v), nil
	case *big.Int:
		return encodeBigInt(v), nil
	case []interface{}:
		return encodeList(v)
	default:
		return nil, fmt.Errorf("unsupported type for RLP encoding: %T", value)
	}
}

func encodeBytes(data []byte) []byte {
	if len(data) == 1 && data[0] < 0x80 {
		return data
	}
	if len(data) < 56 {
		return append([]byte{byte(0x80 + len(data))}, data...)
	}
	lengthBytes := encodeLength(len(data))
	return append(append([]byte{byte(0xb7 + len(lengthBytes))}, lengthBytes...), data...)
}

func encodeUint64(value uint64) []byte {
	if value == 0 {
		return []byte{0x80}
	}
	if value < 0x80 {
		return []byte{byte(value)}
	}
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, value)
	start := 0
	for start < len(buf) && buf[start] == 0 {
		start++
	}
	if start == len(buf) {
		return []byte{0x80}
	}
	return encodeBytes(buf[start:])
}

func encodeBigInt(value *big.Int) []byte {
	if value.Sign() == 0 {
		return []byte{0x80}
	}
	return encodeBytes(value.Bytes())
}

func encodeList(items []interface{}) ([]byte, error) {
	var buf bytes.Buffer
	for _, item := range items {
		encoded, err := RLPEncode(item)
		if err != nil {
			return nil, err
		}
		buf.Write(encoded)
	}
	data := buf.Bytes()
	if len(data) < 56 {
		return append([]byte{byte(0xc0 + len(data))}, data...), nil
	}
	lengthBytes := encodeLength(len(data))
	return append(append([]byte{byte(0xf7 + len(lengthBytes))}, lengthBytes...), data...), nil
}

func encodeLength(length int) []byte {
	if length < 256 {
		return []byte{byte(length)}
	}
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, uint64(length))
	start := 0
	for start < len(buf) && buf[start] == 0 {
		start++
	}
	return buf[start:]
}

// EncodeTransaction encodes an EVM transaction for signing (EIP-155).
// Transaction format: [nonce, gasPrice, gasLimit, to, value, data, chainId, 0, 0]
func EncodeTransaction(nonce uint64, gasPrice *big.Int, gasLimit uint64, to []byte, value *big.Int, data []byte, chainID uint64) ([]byte, error) {
	toBytes := make([]byte, 20)
	if len(to) > 0 {
		copy(toBytes, to)
	}
	txList := []interface{}{
		nonce,
		gasPrice,
		gasLimit,
		toBytes,
		value,
		data,
		chainID,
		uint64(0),
		uint64(0),
	}
	return encodeList(txList)
}

// EncodeSignedTransaction encodes a signed transaction with v, r, s values.
func EncodeSignedTransaction(nonce uint64, gasPrice *big.Int, gasLimit uint64, to []byte, value *big.Int, data []byte, chainID uint64, v uint64, r *big.Int, s *big.Int) ([]byte, error) {
	toBytes := make([]byte, 20)
	if len(to) > 0 {
		copy(toBytes, to)
	}
	txList := []interface{}{
		nonce,
		gasPrice,
		gasLimit,
		toBytes,
		value,
		data,
		v,
		r,
		s,
	}
	return encodeList(txList)
}

func HexToBytes(hexStr string) ([]byte, error) {
	if len(hexStr) >= 2 && hexStr[:2] == "0x" {
		hexStr = hexStr[2:]
	}
	for len(hexStr) > 0 && hexStr[0] == '0' {
		hexStr = hexStr[1:]
	}
	if len(hexStr) == 0 {
		return []byte{0}, nil
	}
	if len(hexStr)%2 != 0 {
		hexStr = "0" + hexStr
	}
	result := make([]byte, len(hexStr)/2)
	for i := 0; i < len(hexStr); i += 2 {
		var b byte
		fmt.Sscanf(hexStr[i:i+2], "%02x", &b)
		result[i/2] = b
	}
	return result, nil
}

func AddressToBytes(address string) ([]byte, error) {
	if len(address) >= 2 && address[:2] == "0x" {
		address = address[2:]
	}
	if len(address) != 40 {
		return nil, fmt.Errorf("invalid address length: expected 40 hex characters, got %d", len(address))
	}
	return HexToBytes("0x" + address)
}





