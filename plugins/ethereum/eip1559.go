package ethereum

import (
	"bytes"
	"fmt"
	"math/big"
)

// EncodeEIP1559Unsigned encodes the EIP-1559 signing payload:
// 0x02 || rlp([chainId, nonce, maxPriorityFeePerGas, maxFeePerGas, gasLimit, to, value, data, accessList])
func EncodeEIP1559Unsigned(chainID uint64, nonce uint64, maxPrio *big.Int, maxFee *big.Int, gasLimit uint64, to []byte, value *big.Int, data []byte) ([]byte, error) {
	toBytes := make([]byte, 20)
	if len(to) > 0 {
		copy(toBytes, to)
	}
	accessList := []interface{}{} // empty
	inner := []interface{}{
		chainID,
		nonce,
		maxPrio,
		maxFee,
		gasLimit,
		toBytes,
		value,
		data,
		accessList,
	}
	enc, err := encodeList(inner)
	if err != nil {
		return nil, err
	}
	return append([]byte{0x02}, enc...), nil
}

// EncodeEIP1559Signed encodes the signed EIP-1559 tx:
// 0x02 || rlp([chainId, nonce, maxPriorityFeePerGas, maxFeePerGas, gasLimit, to, value, data, accessList, yParity, r, s])
func EncodeEIP1559Signed(chainID uint64, nonce uint64, tx map[string]interface{}, gasLimit uint64, to []byte, value *big.Int, data []byte, yParity uint64, r *big.Int, s *big.Int) ([]byte, error) {
	maxFeeStr := getString(tx, "max_fee_per_gas", "")
	maxPrioStr := getString(tx, "max_priority_fee_per_gas", "")
	if maxFeeStr == "" || maxPrioStr == "" {
		return nil, fmt.Errorf("missing max fees for eip1559")
	}
	maxFee := new(big.Int)
	if _, ok := maxFee.SetString(maxFeeStr, 0); !ok {
		return nil, fmt.Errorf("invalid max_fee_per_gas: %s", maxFeeStr)
	}
	maxPrio := new(big.Int)
	if _, ok := maxPrio.SetString(maxPrioStr, 0); !ok {
		return nil, fmt.Errorf("invalid max_priority_fee_per_gas: %s", maxPrioStr)
	}
	toBytes := make([]byte, 20)
	if len(to) > 0 {
		copy(toBytes, to)
	}
	accessList := []interface{}{} // empty
	inner := []interface{}{
		chainID,
		nonce,
		maxPrio,
		maxFee,
		gasLimit,
		toBytes,
		value,
		data,
		accessList,
		yParity,
		r,
		s,
	}
	enc, err := encodeList(inner)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	buf.WriteByte(0x02)
	buf.Write(enc)
	return buf.Bytes(), nil
}





