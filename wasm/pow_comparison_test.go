package wasm

import (
	"crypto/sha256"
	"math/bits"
	"slices"
)

func powOracleValid(data []byte, hash [32]byte, nonce, difficulty uint32) bool {
	if difficulty > 256 {
		return false
	}
	selector := byte(0)
	if len(data) > 0 {
		j := uint64(nonce) % (2 * uint64(len(data)))
		selector = data[j/2]
		if j%2 == 0 {
			selector >>= 4
		}
		selector &= 15
	}
	switch selector / 2 {
	case 1:
		slices.Reverse(hash[:])
	case 2:
		for i := range hash {
			hash[i] = bits.Reverse8(hash[i])
		}
	case 3:
		slices.Reverse(hash[:])
		for i := range hash {
			hash[i] = bits.Reverse8(hash[i])
		}
	case 4, 5, 6:
		shift := int(selector/2-3) * 8
		hash = [32]byte(append(hash[shift:32:32], hash[:shift]...))
	case 7:
		for i := 0; i < len(hash); i += 2 {
			hash[i], hash[i+1] = hash[i+1], hash[i]
		}
	}
	target := sha256.Sum256(append([]byte("anubis-pow-target-v2"), data...))
	leading := 0
	for i, b := range hash {
		if selector&1 != 0 {
			b = ^b
		}
		b ^= target[i]
		leading += bits.LeadingZeros8(b)
		if b != 0 {
			break
		}
	}
	return uint32(leading) >= difficulty
}
