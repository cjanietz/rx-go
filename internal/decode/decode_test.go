package decode

import (
	"errors"
	"reflect"
	"testing"
)

func TestDecodeScalars(t *testing.T) {
	tests := []struct {
		name string
		data string
		want any
	}{
		{name: "int", data: "+2", want: int64(1)},
		{name: "float", data: "+9Q*3", want: 3.14},
		{name: "string", data: "hello,5", want: "hello"},
		{name: "bool", data: "'t", want: true},
		{name: "array", data: "+2+4+6;6", want: []any{int64(1), int64(2), int64(3)}},
		{name: "object", data: "+4b,1+2a,1:a", want: map[string]any{"a": int64(1), "b": int64(2)}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got any
			if err := Unmarshal([]byte(tt.data), &got); err != nil {
				t.Fatalf("Unmarshal() error = %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestDecodeCompositeTargets(t *testing.T) {
	t.Run("pointer allocates", func(t *testing.T) {
		var dst *int
		if err := Unmarshal([]byte("+2"), &dst); err != nil {
			t.Fatalf("Unmarshal() error = %v", err)
		}
		if dst == nil || *dst != 1 {
			t.Fatalf("got %#v, want pointer to 1", dst)
		}
	})

	t.Run("slice allocates", func(t *testing.T) {
		var dst []int
		if err := Unmarshal([]byte("+2+4+6;6"), &dst); err != nil {
			t.Fatalf("Unmarshal() error = %v", err)
		}
		want := []int{1, 2, 3}
		if !reflect.DeepEqual(dst, want) {
			t.Fatalf("got %#v, want %#v", dst, want)
		}
	})

	t.Run("map allocates", func(t *testing.T) {
		var dst map[string]int
		if err := Unmarshal([]byte("+4b,1+2a,1:a"), &dst); err != nil {
			t.Fatalf("Unmarshal() error = %v", err)
		}
		want := map[string]int{"a": 1, "b": 2}
		if !reflect.DeepEqual(dst, want) {
			t.Fatalf("got %#v, want %#v", dst, want)
		}
	})
}

func TestDecodeTypeMismatch(t *testing.T) {
	var dst int
	err := Unmarshal([]byte("hello,5"), &dst)
	if err == nil {
		t.Fatal("expected error")
	}

	var typeErr *TypeError
	if !errors.As(err, &typeErr) {
		t.Fatalf("got %T, want *decode.TypeError", err)
	}
	if typeErr.Value != "string" {
		t.Fatalf("Value = %q, want %q", typeErr.Value, "string")
	}
	if typeErr.Type != reflect.TypeFor[int]() {
		t.Fatalf("Type = %v, want %v", typeErr.Type, reflect.TypeFor[int]())
	}
}

func TestDecodeStructByRXTag(t *testing.T) {
	type target struct {
		Name string `rx:"name"`
	}

	var dst target
	err := Unmarshal([]byte("alice,5name,4:9"), &dst)
	if err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if dst.Name != "alice" {
		t.Fatalf("Name = %q, want %q", dst.Name, "alice")
	}
}

func TestDecodeStructCaseInsensitiveFallback(t *testing.T) {
	type target struct {
		DisplayName string
	}

	var dst target
	err := Unmarshal([]byte("alice,5displayname,b:i"), &dst)
	if err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if dst.DisplayName != "alice" {
		t.Fatalf("DisplayName = %q, want %q", dst.DisplayName, "alice")
	}
}

func TestDecodeUnknownKeysIgnored(t *testing.T) {
	type target struct {
		Name string
	}

	var dst target
	err := Unmarshal([]byte("skip,4extra,5alice,5Name,4:i"), &dst)
	if err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if dst.Name != "alice" {
		t.Fatalf("Name = %q, want %q", dst.Name, "alice")
	}
}

func TestDecodeDuplicateKeysLastWins(t *testing.T) {
	type target struct {
		Name string
	}

	var dst target
	err := Unmarshal([]byte("second,6Name,4first,5Name,4:k"), &dst)
	if err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if dst.Name != "second" {
		t.Fatalf("Name = %q, want %q", dst.Name, "second")
	}
}
