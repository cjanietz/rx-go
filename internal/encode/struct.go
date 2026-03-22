package encode

import (
	"reflect"

	"github.com/cjanietz/rx-go/internal/plan"
)

func appendStruct(dst []byte, v reflect.Value) ([]byte, error) {
	pln, err := plan.Load(v.Type())
	if err != nil {
		return nil, err
	}

	fields := make([]objectField, 0, len(pln.Fields))
	for _, field := range pln.Fields {
		fv, ok := fieldByIndex(v, field.Index)
		if !ok {
			continue
		}
		if field.TagOptions.Options["omitempty"] && isEmptyValue(fv) {
			continue
		}

		encoded, err := encodeValue(nil, fv)
		if err != nil {
			return nil, err
		}
		fields = append(fields, objectField{key: field.RXName, value: encoded})
	}

	return appendObject(dst, fields), nil
}

func fieldByIndex(v reflect.Value, index []int) (reflect.Value, bool) {
	current := v
	for _, idx := range index {
		for current.Kind() == reflect.Pointer {
			if current.IsNil() {
				return reflect.Value{}, false
			}
			current = current.Elem()
		}
		if current.Kind() != reflect.Struct {
			return reflect.Value{}, false
		}
		current = current.Field(idx)
	}
	return current, true
}

func isEmptyValue(v reflect.Value) bool {
	if !v.IsValid() {
		return true
	}
	return v.IsZero()
}
