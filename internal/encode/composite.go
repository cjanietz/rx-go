package encode

import (
	"reflect"
	"sort"
)

func appendArray(dst []byte, v reflect.Value) ([]byte, error) {
	if v.Kind() == reflect.Slice && v.IsNil() {
		return append(dst, '\'', 'n'), nil
	}

	content := make([]byte, 0, v.Len()*4)
	for i := 0; i < v.Len(); i++ {
		var err error
		content, err = encodeValue(content, v.Index(i))
		if err != nil {
			return nil, err
		}
	}

	dst = append(dst, content...)
	dst = append(dst, ';')
	return appendB64(dst, int64(len(content))), nil
}

func appendMap(dst []byte, v reflect.Value) ([]byte, error) {
	if v.IsNil() {
		return append(dst, '\'', 'n'), nil
	}
	if v.Type().Key().Kind() != reflect.String {
		return nil, unsupportedTypeErrorValue(v)
	}

	keys := make([]string, 0, v.Len())
	iter := v.MapRange()
	for iter.Next() {
		keys = append(keys, iter.Key().String())
	}
	sort.Strings(keys)

	fields := make([]objectField, 0, len(keys))
	for _, key := range keys {
		value, err := encodeValue(nil, v.MapIndex(reflect.ValueOf(key)))
		if err != nil {
			return nil, err
		}
		fields = append(fields, objectField{key: key, value: value})
	}

	return appendObject(dst, fields), nil
}
