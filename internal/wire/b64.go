package wire

import "fmt"

var b64Decode [256]byte

func init() {
	for i := range b64Decode {
		b64Decode[i] = 0xff
	}
	const chars = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ-_"
	for i := range chars {
		b64Decode[chars[i]] = byte(i)
	}
}

func isB64(b byte) bool {
	return b64Decode[b] != 0xff
}

func b64Read(data []byte, left, right int) (int64, error) {
	if left < 0 || right < left || right > len(data) {
		return 0, fmt.Errorf("rx: invalid base64 span")
	}
	var n int64
	for i := left; i < right; i++ {
		digit := b64Decode[data[i]]
		if digit == 0xff {
			return 0, fmt.Errorf("rx: invalid base64 digit %q", data[i])
		}
		n = n*64 + int64(digit)
	}
	return n, nil
}

func fromZigZag(n int64) int64 {
	if n&1 == 0 {
		return n >> 1
	}
	return -((n + 1) >> 1)
}
