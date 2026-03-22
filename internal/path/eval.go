package path

import (
	"strconv"

	"github.com/cjanietz/rx-go/internal/wire"
)

type PathNotFoundError struct {
	Path    string
	Segment string
}

func (e *PathNotFoundError) Error() string {
	if e == nil {
		return "rx: path not found"
	}
	if e.Segment == "" {
		return "rx: path not found " + strconv.Quote(e.Path)
	}
	return "rx: path not found " + strconv.Quote(e.Path) + " at segment " + strconv.Quote(e.Segment)
}

type PathTypeError struct {
	Path      string
	Segment   string
	Want      string
	Actual    wire.Kind
	Container wire.Kind
}

func (e *PathTypeError) Error() string {
	if e == nil {
		return "rx: invalid path traversal"
	}
	msg := "rx: invalid path traversal " + strconv.Quote(e.Path)
	if e.Segment != "" {
		msg += " at segment " + strconv.Quote(e.Segment)
	}
	if e.Want != "" {
		msg += ": want " + e.Want
	}
	return msg
}

func Eval(data []byte, path string, segments []Segment) (wire.Cursor, error) {
	limits := wire.DefaultLimits()
	current := wire.Cursor{Data: data, Right: len(data)}
	if err := wire.Read(&current, limits); err != nil {
		return wire.Cursor{}, err
	}

	for _, segment := range segments {
		next, err := evalSegment(current, path, segment, limits)
		if err != nil {
			return wire.Cursor{}, err
		}
		current = next
	}

	return current, nil
}

func evalSegment(current wire.Cursor, path string, segment Segment, limits wire.Limits) (wire.Cursor, error) {
	switch current.Kind {
	case wire.ObjectKind:
		next, ok, err := wire.FindKey(current, wire.PrepareKey(segment.Text), limits)
		if err != nil {
			return wire.Cursor{}, err
		}
		if !ok {
			return wire.Cursor{}, &PathNotFoundError{Path: path, Segment: segment.Text}
		}
		return next, nil
	case wire.ArrayKind:
		index, ok := parseIndex(segment.Text)
		if !ok {
			return wire.Cursor{}, &PathTypeError{Path: path, Segment: segment.Text, Want: "array index", Container: current.Kind, Actual: current.Kind}
		}
		next, err := wire.SeekChild(current, index, limits)
		if err != nil {
			return wire.Cursor{}, &PathNotFoundError{Path: path, Segment: segment.Text}
		}
		return next, nil
	default:
		want := "object key or array index"
		if _, ok := parseIndex(segment.Text); ok {
			want = "array"
		} else {
			want = "object"
		}
		return wire.Cursor{}, &PathTypeError{Path: path, Segment: segment.Text, Want: want, Actual: current.Kind, Container: current.Kind}
	}
}

func parseIndex(text string) (int, bool) {
	if text == "" {
		return 0, false
	}
	for i := 0; i < len(text); i++ {
		if text[i] < '0' || text[i] > '9' {
			return 0, false
		}
	}
	index, err := strconv.Atoi(text)
	if err != nil {
		return 0, false
	}
	return index, true
}
