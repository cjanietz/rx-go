package rx

import (
	"bytes"
	"io"
	"reflect"
	"strings"

	idecode "github.com/cjanietz/rx-go/internal/decode"
	iencode "github.com/cjanietz/rx-go/internal/encode"
	ipath "github.com/cjanietz/rx-go/internal/path"
)

type Encoder struct {
	w io.Writer
}

func NewEncoder(w io.Writer) *Encoder {
	return &Encoder{w: w}
}

func (e *Encoder) Encode(v any) error {
	if e == nil || e.w == nil {
		return ErrNotImplemented
	}
	data, err := iencode.Marshal(v)
	if err != nil {
		return err
	}
	if _, err := e.w.Write(data); err != nil {
		return err
	}
	if _, err := e.w.Write([]byte{'\n'}); err != nil {
		return err
	}
	return nil
}

type Decoder struct {
	r io.Reader
}

func NewDecoder(r io.Reader) *Decoder {
	return &Decoder{r: r}
}

func (d *Decoder) Decode(v any) error {
	if err := validateUnmarshalTarget(v); err != nil {
		return err
	}
	if d == nil || d.r == nil {
		return ErrNotImplemented
	}
	data, err := io.ReadAll(d.r)
	if err != nil {
		return err
	}
	data = bytes.TrimSpace(data)
	return convertDecodeError(idecode.Unmarshal(data, v))
}

func Marshal(v any) ([]byte, error) {
	return iencode.Marshal(v)
}

func Unmarshal(data []byte, v any) error {
	if err := validateUnmarshalTarget(v); err != nil {
		return err
	}
	return convertDecodeError(idecode.Unmarshal(data, v))
}

func convertDecodeError(err error) error {
	if err == nil {
		return nil
	}
	if typeErr, ok := err.(*idecode.TypeError); ok {
		return &UnmarshalTypeError{
			Value:  typeErr.Value,
			Type:   typeErr.Type,
			Offset: typeErr.Offset,
		}
	}
	return err
}

func ValueAt(data []byte, path string) ([]byte, error) {
	if err := validatePath(path); err != nil {
		return nil, err
	}
	segments, err := ipath.Parse(path)
	if err != nil {
		return nil, err
	}
	cursor, err := ipath.Eval(data, path, segments)
	if err != nil {
		return nil, err
	}
	return data[cursor.Left:cursor.Right], nil
}

func SetAt(data []byte, path string, value any) ([]byte, error) {
	if err := validatePath(path); err != nil {
		return nil, err
	}
	_, _ = data, value
	return nil, ErrNotImplemented
}

func validateUnmarshalTarget(v any) error {
	if v == nil {
		return &InvalidUnmarshalError{}
	}
	t := reflect.TypeOf(v)
	if t.Kind() != reflect.Pointer {
		return &InvalidUnmarshalError{Type: t}
	}
	if reflect.ValueOf(v).IsNil() {
		return &InvalidUnmarshalError{Type: t}
	}
	return nil
}

func validatePath(path string) error {
	trimmed := strings.TrimSpace(path)
	if trimmed == "" {
		return &InvalidPathError{Path: path, Reason: "empty path"}
	}
	if trimmed != path {
		return &InvalidPathError{Path: path, Reason: "leading or trailing whitespace"}
	}
	return nil
}
