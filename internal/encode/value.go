package encode

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func appendFloat(dst []byte, f float64) ([]byte, error) {
	switch {
	case math.IsNaN(f):
		return append(dst, '\'', 'n', 'a', 'n'), nil
	case math.IsInf(f, 1):
		return append(dst, '\'', 'i', 'n', 'f'), nil
	case math.IsInf(f, -1):
		return append(dst, '\'', 'n', 'i', 'f'), nil
	}

	text := strconv.FormatFloat(f, 'g', -1, 64)
	mantissa, exponent, err := decimalParts(text)
	if err != nil {
		return nil, err
	}
	dst = appendSignedInt(dst, mantissa)
	dst = append(dst, '*')
	dst = appendB64(dst, zigZag(exponent))
	return dst, nil
}

func appendString(dst []byte, s string) []byte {
	dst = append(dst, s...)
	dst = append(dst, ',')
	return appendB64(dst, int64(len(s)))
}

func decimalParts(text string) (int64, int64, error) {
	base := text
	exp10 := int64(0)
	if idx := strings.IndexAny(base, "eE"); idx >= 0 {
		extra, err := strconv.ParseInt(base[idx+1:], 10, 64)
		if err != nil {
			return 0, 0, fmt.Errorf("rx: unsupported float %q", text)
		}
		exp10 = extra
		base = base[:idx]
	}

	sign := int64(1)
	if strings.HasPrefix(base, "-") {
		sign = -1
		base = base[1:]
	}

	if dot := strings.IndexByte(base, '.'); dot >= 0 {
		exp10 -= int64(len(base) - dot - 1)
		base = base[:dot] + base[dot+1:]
	}

	base = strings.TrimLeft(base, "0")
	if base == "" {
		base = "0"
	}
	for len(base) > 1 && strings.HasSuffix(base, "0") {
		base = base[:len(base)-1]
		exp10++
	}

	mantissa, err := strconv.ParseInt(base, 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("rx: unsupported float %q", text)
	}
	return sign * mantissa, exp10, nil
}
