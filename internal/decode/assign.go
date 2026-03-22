package decode

import (
	"fmt"
	"reflect"

	"github.com/cjanietz/rx-go/internal/wire"
)

func decodeValue(c wire.Cursor, dst reflect.Value) error {
	if !dst.IsValid() {
		return nil
	}

	if dst.Kind() == reflect.Pointer {
		if isNullLike(c.Kind) {
			dst.SetZero()
			return nil
		}
		if dst.IsNil() {
			dst.Set(reflect.New(dst.Type().Elem()))
		}
		return decodeValue(c, dst.Elem())
	}

	if isNullLike(c.Kind) {
		switch dst.Kind() {
		case reflect.Interface, reflect.Map, reflect.Slice:
			dst.SetZero()
		}
		return nil
	}

	if dst.Kind() == reflect.Interface && dst.NumMethod() == 0 {
		value, err := decodeIntoInterface(c)
		if err != nil {
			return err
		}
		dst.Set(reflect.ValueOf(value))
		return nil
	}

	switch c.Kind {
	case wire.TrueKind, wire.FalseKind:
		return decodeBool(c, dst)
	case wire.StringKind, wire.ChainKind:
		return decodeString(c, dst)
	case wire.RefKind:
		return &TypeError{Value: "ref", Type: dst.Type(), Offset: int64(c.Right)}
	case wire.IntKind:
		return decodeInt(c, dst)
	case wire.FloatKind:
		return decodeFloat(c, dst)
	case wire.ArrayKind:
		return decodeArray(c, dst)
	case wire.ObjectKind:
		return decodeObject(c, dst)
	default:
		return &TypeError{Value: kindName(c.Kind), Type: dst.Type(), Offset: int64(c.Right)}
	}
}

func decodeBool(c wire.Cursor, dst reflect.Value) error {
	if dst.Kind() != reflect.Bool {
		return &TypeError{Value: "bool", Type: dst.Type(), Offset: int64(c.Right)}
	}
	dst.SetBool(c.Kind == wire.TrueKind)
	return nil
}

func decodeString(c wire.Cursor, dst reflect.Value) error {
	if dst.Kind() != reflect.String {
		return &TypeError{Value: kindName(c.Kind), Type: dst.Type(), Offset: int64(c.Right)}
	}
	s, err := wire.ResolveString(c, wire.DefaultLimits())
	if err != nil {
		return err
	}
	dst.SetString(s)
	return nil
}

func decodeInt(c wire.Cursor, dst reflect.Value) error {
	switch dst.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if dst.OverflowInt(c.Value) {
			return &TypeError{Value: "int", Type: dst.Type(), Offset: int64(c.Right)}
		}
		dst.SetInt(c.Value)
		return nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		if c.Value < 0 || dst.OverflowUint(uint64(c.Value)) {
			return &TypeError{Value: "int", Type: dst.Type(), Offset: int64(c.Right)}
		}
		dst.SetUint(uint64(c.Value))
		return nil
	case reflect.Float32, reflect.Float64:
		dst.SetFloat(float64(c.Value))
		return nil
	default:
		return &TypeError{Value: "int", Type: dst.Type(), Offset: int64(c.Right)}
	}
}

func decodeFloat(c wire.Cursor, dst reflect.Value) error {
	if dst.Kind() != reflect.Float32 && dst.Kind() != reflect.Float64 {
		return &TypeError{Value: "float", Type: dst.Type(), Offset: int64(c.Right)}
	}
	dst.SetFloat(c.Float)
	return nil
}

func decodeArray(c wire.Cursor, dst reflect.Value) error {
	children, err := collectArrayChildren(c)
	if err != nil {
		return err
	}

	switch dst.Kind() {
	case reflect.Slice:
		slice := reflect.MakeSlice(dst.Type(), len(children), len(children))
		for i, child := range children {
			if err := decodeValue(child, slice.Index(i)); err != nil {
				return err
			}
		}
		dst.Set(slice)
		return nil
	case reflect.Array:
		for i := 0; i < dst.Len() && i < len(children); i++ {
			if err := decodeValue(children[i], dst.Index(i)); err != nil {
				return err
			}
		}
		return nil
	default:
		return &TypeError{Value: "array", Type: dst.Type(), Offset: int64(c.Right)}
	}
}

func decodeObjectToMap(c wire.Cursor, dst reflect.Value) error {
	if dst.Kind() != reflect.Map {
		return &TypeError{Value: "object", Type: dst.Type(), Offset: int64(c.Right)}
	}
	keyKind := dst.Type().Key().Kind()
	if keyKind != reflect.String && keyKind != reflect.Int && keyKind != reflect.Int8 && keyKind != reflect.Int16 && keyKind != reflect.Int32 && keyKind != reflect.Int64 && keyKind != reflect.Uint && keyKind != reflect.Uint8 && keyKind != reflect.Uint16 && keyKind != reflect.Uint32 && keyKind != reflect.Uint64 && keyKind != reflect.Uintptr {
		return &TypeError{Value: "object", Type: dst.Type(), Offset: int64(c.Right)}
	}
	if dst.IsNil() {
		dst.Set(reflect.MakeMap(dst.Type()))
	}

	right := int(c.Value)
	for right > c.Left {
		keyCursor := wire.Cursor{Data: c.Data, Right: right}
		if err := wire.Read(&keyCursor, wire.DefaultLimits()); err != nil {
			return err
		}
		keyText, err := wire.ResolveString(keyCursor, wire.DefaultLimits())
		if err != nil {
			return err
		}
		valueCursor := wire.Cursor{Data: c.Data, Right: keyCursor.Left}
		if err := wire.Read(&valueCursor, wire.DefaultLimits()); err != nil {
			return err
		}

		mapKey, err := decodeMapKey(keyText, dst.Type().Key())
		if err != nil {
			return err
		}
		mapValue := reflect.New(dst.Type().Elem()).Elem()
		if err := decodeValue(valueCursor, mapValue); err != nil {
			return err
		}
		dst.SetMapIndex(mapKey, mapValue)
		right = valueCursor.Left
	}
	return nil
}

func decodeIntoInterface(c wire.Cursor) (any, error) {
	switch c.Kind {
	case wire.TrueKind:
		return true, nil
	case wire.FalseKind:
		return false, nil
	case wire.NullKind, wire.UndefinedKind:
		return nil, nil
	case wire.IntKind:
		return c.Value, nil
	case wire.FloatKind:
		return c.Float, nil
	case wire.StringKind, wire.ChainKind:
		return wire.ResolveString(c, wire.DefaultLimits())
	case wire.RefKind:
		return nil, &TypeError{Value: "ref"}
	case wire.ArrayKind:
		children, err := collectArrayChildren(c)
		if err != nil {
			return nil, err
		}
		out := make([]any, len(children))
		for i, child := range children {
			value, err := decodeIntoInterface(child)
			if err != nil {
				return nil, err
			}
			out[i] = value
		}
		return out, nil
	case wire.ObjectKind:
		out := make(map[string]any)
		right := int(c.Value)
		for right > c.Left {
			keyCursor := wire.Cursor{Data: c.Data, Right: right}
			if err := wire.Read(&keyCursor, wire.DefaultLimits()); err != nil {
				return nil, err
			}
			key, err := wire.ResolveString(keyCursor, wire.DefaultLimits())
			if err != nil {
				return nil, err
			}
			valueCursor := wire.Cursor{Data: c.Data, Right: keyCursor.Left}
			if err := wire.Read(&valueCursor, wire.DefaultLimits()); err != nil {
				return nil, err
			}
			value, err := decodeIntoInterface(valueCursor)
			if err != nil {
				return nil, err
			}
			out[key] = value
			right = valueCursor.Left
		}
		return out, nil
	default:
		return nil, fmt.Errorf("rx: unsupported kind %d", c.Kind)
	}
}

func collectArrayChildren(c wire.Cursor) ([]wire.Cursor, error) {
	right := int(c.Value)
	children := make([]wire.Cursor, 0)
	for right > c.Left {
		child := wire.Cursor{Data: c.Data, Right: right}
		if err := wire.Read(&child, wire.DefaultLimits()); err != nil {
			return nil, err
		}
		children = append(children, child)
		right = child.Left
	}
	for i, j := 0, len(children)-1; i < j; i, j = i+1, j-1 {
		children[i], children[j] = children[j], children[i]
	}
	return children, nil
}

func isNullLike(kind wire.Kind) bool {
	return kind == wire.NullKind || kind == wire.UndefinedKind
}

func kindName(kind wire.Kind) string {
	switch kind {
	case wire.IntKind:
		return "int"
	case wire.FloatKind:
		return "float"
	case wire.StringKind, wire.ChainKind:
		return "string"
	case wire.TrueKind, wire.FalseKind:
		return "bool"
	case wire.ArrayKind:
		return "array"
	case wire.ObjectKind:
		return "object"
	case wire.RefKind:
		return "ref"
	case wire.NullKind, wire.UndefinedKind:
		return "null"
	default:
		return "value"
	}
}
