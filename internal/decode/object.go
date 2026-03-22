package decode

import (
	"reflect"
	"strconv"
	"strings"

	"github.com/cjanietz/rx-go/internal/plan"
	"github.com/cjanietz/rx-go/internal/wire"
)

func decodeObject(c wire.Cursor, dst reflect.Value) error {
	switch dst.Kind() {
	case reflect.Map:
		return decodeObjectToMap(c, dst)
	case reflect.Struct:
		return decodeObjectToStruct(c, dst)
	default:
		return &TypeError{Value: "object", Type: dst.Type(), Offset: int64(c.Right)}
	}
}

func decodeObjectToStruct(c wire.Cursor, dst reflect.Value) error {
	tp, err := plan.Load(dst.Type())
	if err != nil {
		return err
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

		fieldIndex, ok := tp.Exact[keyText]
		if !ok {
			fieldIndex, ok = tp.Folded[strings.ToLower(keyText)]
		}
		if ok {
			field, err := fieldByIndex(dst, tp.Fields[fieldIndex].Index)
			if err != nil {
				return err
			}
			if err := decodeValue(valueCursor, field); err != nil {
				return err
			}
		}

		right = valueCursor.Left
	}
	return nil
}

func fieldByIndex(dst reflect.Value, index []int) (reflect.Value, error) {
	field := dst
	for _, part := range index {
		if field.Kind() == reflect.Pointer {
			if field.IsNil() {
				field.Set(reflect.New(field.Type().Elem()))
			}
			field = field.Elem()
		}
		field = field.Field(part)
	}
	if field.Kind() == reflect.Pointer && field.IsNil() {
		field.Set(reflect.New(field.Type().Elem()))
	}
	return field, nil
}

func decodeMapKey(text string, t reflect.Type) (reflect.Value, error) {
	switch t.Kind() {
	case reflect.String:
		v := reflect.New(t).Elem()
		v.SetString(text)
		return v, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(text, 10, t.Bits())
		if err != nil {
			return reflect.Value{}, &TypeError{Value: "object", Type: t}
		}
		v := reflect.New(t).Elem()
		v.SetInt(n)
		return v, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		n, err := strconv.ParseUint(text, 10, t.Bits())
		if err != nil {
			return reflect.Value{}, &TypeError{Value: "object", Type: t}
		}
		v := reflect.New(t).Elem()
		v.SetUint(n)
		return v, nil
	default:
		return reflect.Value{}, &TypeError{Value: "object", Type: t}
	}
}
