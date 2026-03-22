package decode

import (
	"reflect"
	"strconv"
)

type TypeError struct {
	Value  string
	Type   reflect.Type
	Offset int64
}

func (e *TypeError) Error() string {
	if e == nil {
		return "rx: cannot unmarshal value"
	}
	if e.Type == nil {
		return "rx: cannot unmarshal " + e.Value
	}
	msg := "rx: cannot unmarshal " + e.Value + " into Go value of type " + e.Type.String()
	if e.Offset > 0 {
		msg += " at offset " + strconv.FormatInt(e.Offset, 10)
	}
	return msg
}
