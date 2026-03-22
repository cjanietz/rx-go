package rx

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	iencode "github.com/cjanietz/rx-go/internal/encode"
)

type encodeVector struct {
	Name   string                   `json:"name"`
	Value  encodeVectorValue        `json:"value"`
	Want   string                   `json:"want"`
	Decode encodeVectorDecodeTarget `json:"decode"`
}

type encodeVectorValue struct {
	Kind   string                       `json:"kind"`
	Bool   bool                         `json:"bool,omitempty"`
	Number float64                      `json:"number,omitempty"`
	String string                       `json:"string,omitempty"`
	Items  []encodeVectorValue          `json:"items,omitempty"`
	Pairs  map[string]encodeVectorValue `json:"pairs,omitempty"`
}

type encodeVectorDecodeTarget struct {
	Kind string `json:"kind"`
}

type pathVector struct {
	Name string `json:"name"`
	Data string `json:"data"`
	Path string `json:"path"`
	Want string `json:"want"`
}

func TestUnmarshalRejectsInvalidTargets(t *testing.T) {
	tests := []struct {
		name string
		in   any
		want string
	}{
		{name: "nil", in: nil, want: "rx: Unmarshal(nil)"},
		{name: "non-pointer", in: 1, want: "rx: Unmarshal(non-pointer int)"},
		{name: "nil-pointer", in: (*int)(nil), want: "rx: Unmarshal(nil *int)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Unmarshal(nil, tt.in)
			if err == nil {
				t.Fatal("expected error")
			}
			if err.Error() != tt.want {
				t.Fatalf("got %q, want %q", err.Error(), tt.want)
			}
		})
	}
}

func TestUnmarshalDecodesAfterValidation(t *testing.T) {
	var dst map[string]int
	err := Unmarshal([]byte("+2a,1:5"), &dst)
	if err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if dst["a"] != 1 {
		t.Fatalf("got %#v, want map with decoded value", dst)
	}
}

func TestDecoderDecodeReadsFromReader(t *testing.T) {
	var dst map[string]int
	dec := NewDecoder(bytes.NewReader([]byte("+2a,1:5")))
	if err := dec.Decode(&dst); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if dst["a"] != 1 {
		t.Fatalf("got %#v, want map with decoded value", dst)
	}
}

func TestMarshalMatchesInternalEncode(t *testing.T) {
	type payload struct {
		Name string `rx:"name"`
	}

	want, err := iencode.Marshal(payload{Name: "alice"})
	if err != nil {
		t.Fatalf("internal Marshal() error = %v", err)
	}

	got, err := Marshal(payload{Name: "alice"})
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	if string(got) != string(want) {
		t.Fatalf("Marshal() = %q, want %q", string(got), string(want))
	}
}

func TestEncoderEncodeWritesValueAndNewline(t *testing.T) {
	type payload struct {
		Name string `rx:"name"`
	}

	var buf bytes.Buffer
	enc := NewEncoder(&buf)
	if err := enc.Encode(payload{Name: "alice"}); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	if buf.String() != "alice,5name,4:d\n" {
		t.Fatalf("buffer = %q, want %q", buf.String(), "alice,5name,4:d\\n")
	}
}

func TestDecoderDecodeReadsFromEncoderStream(t *testing.T) {
	type payload struct {
		Name string `rx:"name"`
	}

	var buf bytes.Buffer
	enc := NewEncoder(&buf)
	if err := enc.Encode(payload{Name: "alice"}); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}

	var dst payload
	dec := NewDecoder(bytes.NewReader(buf.Bytes()))
	if err := dec.Decode(&dst); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if dst.Name != "alice" {
		t.Fatalf("Name = %q, want %q", dst.Name, "alice")
	}
}

func TestMarshalRoundTrip(t *testing.T) {
	t.Run("supported values round trip without semantic drift", func(t *testing.T) {
		type tagged struct {
			Name    string `rx:"name"`
			Hidden  string `rx:"-"`
			Comment string `rx:"comment,omitempty"`
		}

		tests := []struct {
			name string
			in   any
			out  any
			want any
		}{
			{name: "bool", in: true, out: new(bool), want: true},
			{name: "slice", in: []string{"go", "rx"}, out: new([]string), want: []string{"go", "rx"}},
			{name: "map", in: map[string]int{"b": 2, "a": 1}, out: new(map[string]int), want: map[string]int{"a": 1, "b": 2}},
			{name: "tagged struct", in: tagged{Name: "alice", Hidden: "ignored"}, out: new(tagged), want: tagged{Name: "alice"}},
			{name: "omitempty struct", in: tagged{Name: "alice", Comment: "hello"}, out: new(tagged), want: tagged{Name: "alice", Comment: "hello"}},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				data, err := Marshal(tt.in)
				if err != nil {
					t.Fatalf("Marshal() error = %v", err)
				}
				if err := Unmarshal(data, tt.out); err != nil {
					t.Fatalf("Unmarshal() error = %v", err)
				}

				got := reflect.ValueOf(tt.out).Elem().Interface()
				if !reflect.DeepEqual(got, tt.want) {
					t.Fatalf("round trip = %#v, want %#v", got, tt.want)
				}
			})
		}
	})
}

func TestEncodeVectors(t *testing.T) {
	vectors := loadEncodeVectors(t)

	for _, vector := range vectors {
		t.Run(vector.Name, func(t *testing.T) {
			input := vector.Value.goValue(t)

			data, err := Marshal(input)
			if err != nil {
				t.Fatalf("Marshal() error = %v", err)
			}
			if string(data) != vector.Want {
				t.Fatalf("Marshal() = %q, want %q", string(data), vector.Want)
			}

			out := vector.Decode.target(t)
			if err := Unmarshal(data, out); err != nil {
				t.Fatalf("Unmarshal() error = %v", err)
			}

			got := reflect.ValueOf(out).Elem().Interface()
			want := vector.Value.decodeValue(t)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("decoded = %#v, want %#v", got, want)
			}
		})
	}
}

func TestEncoderDecodeRoundTrip(t *testing.T) {
	type payload struct {
		Name string `rx:"name"`
	}

	input := payload{Name: "alice"}

	var buf bytes.Buffer
	enc := NewEncoder(&buf)
	if err := enc.Encode(input); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}

	var decoded payload
	dec := NewDecoder(bytes.NewReader(buf.Bytes()))
	if err := dec.Decode(&decoded); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if !reflect.DeepEqual(decoded, input) {
		t.Fatalf("Decode() = %#v, want %#v", decoded, input)
	}

	trimmed := bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
	var unmarshaled payload
	if err := Unmarshal(trimmed, &unmarshaled); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if !reflect.DeepEqual(unmarshaled, input) {
		t.Fatalf("Unmarshal() = %#v, want %#v", unmarshaled, input)
	}
}

func TestPublicUnmarshalAndDecoder(t *testing.T) {
	type target struct {
		Name string
	}

	data := []byte("alice,5Name,4:9")

	t.Run("Unmarshal", func(t *testing.T) {
		var dst target
		if err := Unmarshal(data, &dst); err != nil {
			t.Fatalf("Unmarshal() error = %v", err)
		}
		if dst.Name != "alice" {
			t.Fatalf("Name = %q, want %q", dst.Name, "alice")
		}
	})

	t.Run("Decoder", func(t *testing.T) {
		var dst target
		dec := NewDecoder(bytes.NewReader(data))
		if err := dec.Decode(&dst); err != nil {
			t.Fatalf("Decode() error = %v", err)
		}
		if dst.Name != "alice" {
			t.Fatalf("Name = %q, want %q", dst.Name, "alice")
		}
	})
}

func TestUnmarshalEmbeddedFieldSelection(t *testing.T) {
	type tagged struct {
		Name string `rx:"name"`
	}
	type target struct {
		tagged
		Title string
	}

	var dst target
	err := Unmarshal([]byte("engineer,8Title,5alice,5name,4:m"), &dst)
	if err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if dst.Name != "alice" {
		t.Fatalf("Name = %q, want %q", dst.Name, "alice")
	}
	if dst.Title != "engineer" {
		t.Fatalf("Title = %q, want %q", dst.Title, "engineer")
	}
}

func TestValueAtVectors(t *testing.T) {
	vectors := loadPathVectors(t)

	for _, vector := range vectors {
		t.Run(vector.Name, func(t *testing.T) {
			got, err := ValueAt([]byte(vector.Data), vector.Path)
			if err != nil {
				t.Fatalf("ValueAt() error = %v", err)
			}
			if string(got) != vector.Want {
				t.Fatalf("ValueAt() = %q, want %q", string(got), vector.Want)
			}
		})
	}
}

func TestValueAtErrors(t *testing.T) {
	tests := []struct {
		name  string
		data  []byte
		path  string
		check func(*testing.T, error)
	}{
		{name: "empty", path: "", check: assertPublicError[*InvalidPathError]()},
		{name: "whitespace", path: " /name ", check: assertPublicError[*InvalidPathError]()},
		{name: "missing key", data: []byte("alice,5name,4:d"), path: "/title", check: assertPublicError[*PathNotFoundError]()},
		{name: "wrong container kind", data: []byte("+2+4;4"), path: "/name", check: assertPublicError[*PathTypeError]()},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ValueAt(tt.data, tt.path)
			tt.check(t, err)
		})
	}
}

func assertPublicError[T error]() func(*testing.T, error) {
	return func(t *testing.T, err error) {
		t.Helper()
		if err == nil {
			t.Fatal("expected error")
		}
		var target T
		if !errors.As(err, &target) {
			t.Fatalf("error = %v, want %T", err, target)
		}
	}
}

func loadEncodeVectors(t *testing.T) []encodeVector {
	t.Helper()

	path := filepath.Join("testdata", "encode_vectors.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", path, err)
	}

	var vectors []encodeVector
	if err := json.Unmarshal(data, &vectors); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	return vectors
}

func loadPathVectors(t *testing.T) []pathVector {
	t.Helper()

	path := filepath.Join("testdata", "path_vectors.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", path, err)
	}

	var vectors []pathVector
	if err := json.Unmarshal(data, &vectors); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	return vectors
}

func (v encodeVectorValue) goValue(t *testing.T) any {
	t.Helper()

	switch v.Kind {
	case "nil":
		return nil
	case "bool":
		return v.Bool
	case "number":
		if float64(int(v.Number)) == v.Number {
			return int(v.Number)
		}
		return v.Number
	case "string":
		return v.String
	case "array":
		items := make([]any, 0, len(v.Items))
		for _, item := range v.Items {
			items = append(items, item.goValue(t))
		}
		return items
	case "object":
		out := make(map[string]any, len(v.Pairs))
		for key, item := range v.Pairs {
			out[key] = item.goValue(t)
		}
		return out
	default:
		t.Fatalf("unknown vector value kind %q", v.Kind)
		return nil
	}
}

func (v encodeVectorValue) decodeValue(t *testing.T) any {
	t.Helper()

	switch v.Kind {
	case "nil":
		return nil
	case "bool":
		return v.Bool
	case "number":
		if float64(int(v.Number)) == v.Number {
			return int(v.Number)
		}
		return v.Number
	case "string":
		return v.String
	case "array":
		items := make([]int, 0, len(v.Items))
		for _, item := range v.Items {
			decoded, ok := item.decodeValue(t).(int)
			if !ok {
				t.Fatalf("array vectors only support int values, got %T", item.decodeValue(t))
			}
			items = append(items, decoded)
		}
		return items
	case "object":
		out := make(map[string]int, len(v.Pairs))
		for key, item := range v.Pairs {
			decoded, ok := item.decodeValue(t).(int)
			if !ok {
				t.Fatalf("object vectors only support int values, got %T", item.decodeValue(t))
			}
			out[key] = decoded
		}
		return out
	default:
		t.Fatalf("unknown vector value kind %q", v.Kind)
		return nil
	}
}

func (d encodeVectorDecodeTarget) target(t *testing.T) any {
	t.Helper()

	switch d.Kind {
	case "interface":
		var out any
		return &out
	case "bool":
		var out bool
		return &out
	case "int":
		var out int
		return &out
	case "float64":
		var out float64
		return &out
	case "string":
		var out string
		return &out
	case "[]any":
		var out []any
		return &out
	case "[]int":
		var out []int
		return &out
	case "map[string]int":
		var out map[string]int
		return &out
	default:
		t.Fatalf("unknown decode target kind %q", d.Kind)
		return nil
	}
}
