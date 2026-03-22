package rx

import (
	"errors"
	"reflect"
	"strconv"

	ipath "github.com/cjanietz/rx-go/internal/path"
)

var ErrNotImplemented = errors.New("rx: not implemented")

type InvalidUnmarshalError struct {
	Type reflect.Type
}

type UnmarshalTypeError struct {
	Value  string
	Type   reflect.Type
	Offset int64
}

func (e *UnmarshalTypeError) Error() string {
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

func (e *InvalidUnmarshalError) Error() string {
	if e == nil {
		return "rx: invalid unmarshal target"
	}
	if e.Type == nil {
		return "rx: Unmarshal(nil)"
	}
	if e.Type.Kind() != reflect.Pointer {
		return "rx: Unmarshal(non-pointer " + e.Type.String() + ")"
	}
	return "rx: Unmarshal(nil " + e.Type.String() + ")"
}

type InvalidPathError = ipath.InvalidPathError

type PathNotFoundError = ipath.PathNotFoundError

type PathTypeError = ipath.PathTypeError
