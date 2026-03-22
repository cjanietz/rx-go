package encode

import (
	"fmt"
	"math"
	"reflect"
)

const b64Alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ-_"

// Marshal encodes a supported Go value into RX bytes.
func Marshal(v any) ([]byte, error) {
	if v == nil {
		return []byte("'n"), nil
	}
	buf := make([]byte, 0, 32)
	buf, err := encodeValue(buf, reflect.ValueOf(v))
	if err != nil {
		return nil, err
	}
	return buf, nil
}

func encodeValue(dst []byte, v reflect.Value) ([]byte, error) {
	if !v.IsValid() {
		return append(dst, '\'', 'n'), nil
	}

	switch v.Kind() {
	case reflect.Interface:
		if v.IsNil() {
			return append(dst, '\'', 'n'), nil
		}
		return encodeValue(dst, v.Elem())
	case reflect.Pointer:
		if v.IsNil() {
			return append(dst, '\'', 'n'), nil
		}
		return encodeValue(dst, v.Elem())
	case reflect.Bool:
		if v.Bool() {
			return append(dst, '\'', 't'), nil
		}
		return append(dst, '\'', 'f'), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return appendSignedInt(dst, v.Int()), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		u := v.Uint()
		if u > math.MaxInt64 {
			return nil, fmt.Errorf("rx: unsupported type: %s", v.Type())
		}
		return appendSignedInt(dst, int64(u)), nil
	case reflect.Float32, reflect.Float64:
		return appendFloat(dst, v.Float())
	case reflect.String:
		return appendString(dst, v.String()), nil
	case reflect.Array, reflect.Slice:
		return appendArray(dst, v)
	case reflect.Map:
		return appendMap(dst, v)
	case reflect.Struct:
		return appendStruct(dst, v)
	default:
		return nil, unsupportedTypeErrorValue(v)
	}
}

func appendSignedInt(dst []byte, n int64) []byte {
	dst = append(dst, '+')
	return appendB64(dst, zigZag(n))
}

func appendB64(dst []byte, n int64) []byte {
	if n == 0 {
		return dst
	}
	var digits [11]byte
	i := len(digits)
	for n > 0 {
		i--
		digits[i] = b64Alphabet[n%64]
		n /= 64
	}
	return append(dst, digits[i:]...)
}

func zigZag(n int64) int64 {
	if n >= 0 {
		return n << 1
	}
	return (-n << 1) - 1
}

func unsupportedTypeError(v any) error {
	return fmt.Errorf("rx: unsupported type: %T", v)
}

func unsupportedTypeErrorValue(v reflect.Value) error {
	if !v.IsValid() {
		return unsupportedTypeError(nil)
	}
	return fmt.Errorf("rx: unsupported type: %s", v.Type())
}
