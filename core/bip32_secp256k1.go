package core

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/binary"
	"fmt"

	"github.com/btcsuite/btcd/btcec/v2"
)

// deriveSecp256k1PrivateKey derives a BIP32 private key along the given path using secp256k1.
// Returns (privKeyBytes32, chainCode32).
func deriveSecp256k1PrivateKey(seed []byte, path []uint32) ([]byte, []byte, error) {
	// Master key: I = HMAC-SHA512("Bitcoin seed", seed)
	I := hmacSHA512Bip32([]byte("Bitcoin seed"), seed)
	k := I[:32]
	c := I[32:]

	priv, _ := btcec.PrivKeyFromBytes(k)

	for _, idx := range path {
		var data []byte
		if idx&0x80000000 != 0 {
			// Hardened: 0x00 || ser256(kpar) || ser32(i)
			data = make([]byte, 1+32+4)
			data[0] = 0x00
			copy(data[1:33], priv.Serialize())
			binary.BigEndian.PutUint32(data[33:37], idx)
		} else {
			// Non-hardened: serP(point(kpar)) || ser32(i)
			pub := priv.PubKey().SerializeCompressed()
			data = make([]byte, len(pub)+4)
			copy(data[:len(pub)], pub)
			binary.BigEndian.PutUint32(data[len(pub):], idx)
		}

		I = hmacSHA512Bip32(c, data)
		IL := I[:32]
		IR := I[32:]

		ilPriv, _ := btcec.PrivKeyFromBytes(IL)
		// child = (IL + kpar) mod n
		sum := new(btcec.ModNScalar)
		sum.Set(&ilPriv.Key)
		sum.Add(&priv.Key)
		priv = btcec.PrivKeyFromScalar(sum)
		c = IR
	}

	return priv.Serialize(), c, nil
}

func hmacSHA512Bip32(key, data []byte) []byte {
	mac := hmac.New(sha512.New, key)
	_, _ = mac.Write(data)
	return mac.Sum(nil)
}

func secpDerivationPath(chain string, account, change, address uint32) ([]uint32, error) {
	var coinType uint32
	switch chain {
	case "ethereum":
		coinType = 60
	case "xdc":
		coinType = 550
	default:
		return nil, fmt.Errorf("unsupported secp256k1 chain: %s", chain)
	}
	return []uint32{
		0x80000000 + 44,
		0x80000000 + coinType,
		0x80000000 + account,
		change,
		address,
	}, nil
}


