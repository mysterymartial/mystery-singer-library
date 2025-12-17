package solana

import (
	"bytes"
	"fmt"
)

// ParseTransaction splits a Solana transaction into (sigCount, signatures, message).
// Transaction wire format: shortvec(sigCount) || sigCount*64 signatures || message bytes.
func ParseTransaction(tx []byte) (int, [][]byte, []byte, error) {
	n, off, err := decodeShortVecLen(tx)
	if err != nil {
		return 0, nil, nil, err
	}
	if n < 0 {
		return 0, nil, nil, fmt.Errorf("invalid signature count")
	}
	sigSectionLen := n * 64
	if len(tx) < off+sigSectionLen {
		return 0, nil, nil, fmt.Errorf("transaction too short for %d signatures", n)
	}
	sigs := make([][]byte, n)
	for i := 0; i < n; i++ {
		start := off + i*64
		end := start + 64
		s := make([]byte, 64)
		copy(s, tx[start:end])
		sigs[i] = s
	}
	msg := make([]byte, len(tx)-(off+sigSectionLen))
	copy(msg, tx[off+sigSectionLen:])
	if len(msg) == 0 {
		return 0, nil, nil, fmt.Errorf("missing message bytes")
	}
	return n, sigs, msg, nil
}

// ReplaceSignature returns a new transaction with the signature at signerIndex replaced.
func ReplaceSignature(tx []byte, signerIndex int, signature []byte) ([]byte, error) {
	if len(signature) != 64 {
		return nil, fmt.Errorf("signature must be 64 bytes, got %d", len(signature))
	}
	n, _, msg, err := ParseTransaction(tx)
	if err != nil {
		return nil, err
	}
	if signerIndex < 0 || signerIndex >= n {
		return nil, fmt.Errorf("signer_index out of range: %d (sigCount=%d)", signerIndex, n)
	}

	var buf bytes.Buffer
	buf.Write(encodeShortVecLen(n))
	// Copy all existing signatures, replacing one position.
	_, off, _ := decodeShortVecLen(tx)
	for i := 0; i < n; i++ {
		start := off + i*64
		end := start + 64
		if i == signerIndex {
			buf.Write(signature)
		} else {
			buf.Write(tx[start:end])
		}
	}
	buf.Write(msg)
	return buf.Bytes(), nil
}

// BuildSignedTransactionSingleSig builds a Solana transaction for a single signer.
// Solana tx format: signatures (shortvec) + 64-byte signatures + message bytes.
func BuildSignedTransactionSingleSig(message []byte, signature []byte) ([]byte, error) {
	if len(signature) != 64 {
		return nil, fmt.Errorf("signature must be 64 bytes, got %d", len(signature))
	}

	var buf bytes.Buffer
	buf.Write(encodeShortVecLen(1))
	buf.Write(signature)
	buf.Write(message)
	return buf.Bytes(), nil
}

// encodeShortVecLen encodes a length using Solana shortvec encoding (LEB128-like, 7 bits per byte).
func encodeShortVecLen(n int) []byte {
	if n < 0 {
		return []byte{0}
	}
	var out []byte
	rem := n
	for {
		b := byte(rem & 0x7f)
		rem >>= 7
		if rem == 0 {
			out = append(out, b)
			break
		}
		out = append(out, b|0x80)
	}
	return out
}

// decodeShortVecLen decodes Solana shortvec length and returns (n, bytesConsumed).
func decodeShortVecLen(b []byte) (int, int, error) {
	var out int
	var shift uint
	for i := 0; i < len(b); i++ {
		v := b[i]
		out |= int(v&0x7f) << shift
		if v&0x80 == 0 {
			return out, i + 1, nil
		}
		shift += 7
		if shift > 28 {
			return 0, 0, fmt.Errorf("shortvec too large")
		}
	}
	return 0, 0, fmt.Errorf("incomplete shortvec")
}


