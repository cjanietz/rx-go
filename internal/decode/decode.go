package decode

import (
	"fmt"
	"reflect"

	"github.com/cjanietz/rx-go/internal/wire"
)

func Unmarshal(data []byte, v any) error {
	rv := reflect.ValueOf(v)
	if !rv.IsValid() || rv.Kind() != reflect.Pointer || rv.IsNil() {
		return fmt.Errorf("rx: decode target must be non-nil pointer")
	}
	return DecodeCursor(data, rv.Elem())
}

func DecodeCursor(data []byte, dst reflect.Value) error {
	c := wire.Cursor{Data: data, Right: len(data)}
	if err := wire.Read(&c, wire.DefaultLimits()); err != nil {
		return err
	}
	return decodeValue(c, dst)
}
