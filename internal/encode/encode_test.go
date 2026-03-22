package encode

import (
	"reflect"
	"testing"

	idecode "github.com/cjanietz/rx-go/internal/decode"
)

func TestMarshalStruct(t *testing.T) {
	t.Run("renamed fields use rx tag names", func(t *testing.T) {
		type payload struct {
			Name string `rx:"name"`
		}

		data, err := Marshal(payload{Name: "alice"})
		if err != nil {
			t.Fatalf("Marshal() error = %v", err)
		}
		if string(data) != "alice,5name,4:d" {
			t.Fatalf("Marshal() = %q, want %q", string(data), "alice,5name,4:d")
		}
	})

	t.Run("omitempty omits zero values and keeps non-empty values", func(t *testing.T) {
		type payload struct {
			Name  string `rx:"name,omitempty"`
			Count int    `rx:"count,omitempty"`
		}

		emptyData, err := Marshal(payload{})
		if err != nil {
			t.Fatalf("Marshal() error = %v", err)
		}
		if string(emptyData) != ":" {
			t.Fatalf("Marshal() = %q, want empty object", string(emptyData))
		}

		fullData, err := Marshal(payload{Name: "alice", Count: 2})
		if err != nil {
			t.Fatalf("Marshal() error = %v", err)
		}
		if string(fullData) != "+4count,5alice,5name,4:m" {
			t.Fatalf("Marshal() = %q, want %q", string(fullData), "+4count,5alice,5name,4:m")
		}
	})

	t.Run("ignored fields and nil embedded pointers are skipped", func(t *testing.T) {
		type embedded struct {
			Hidden string `rx:"hidden"`
		}
		type payload struct {
			*embedded
			Name   string `rx:"name"`
			Secret string `rx:"-"`
		}

		data, err := Marshal(payload{Name: "alice", Secret: "ignored"})
		if err != nil {
			t.Fatalf("Marshal() error = %v", err)
		}
		if string(data) != "alice,5name,4:d" {
			t.Fatalf("Marshal() = %q, want %q", string(data), "alice,5name,4:d")
		}
	})
}

func TestMarshalScalars(t *testing.T) {
	tests := []struct {
		name string
		in   any
		want string
	}{
		{name: "nil", in: nil, want: "'n"},
		{name: "true", in: true, want: "'t"},
		{name: "integer", in: 42, want: "+1k"},
		{name: "float", in: 3.14, want: "+9Q*3"},
		{name: "string", in: "hi", want: "hi,2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Marshal(tt.in)
			if err != nil {
				t.Fatalf("Marshal() error = %v", err)
			}
			if string(got) != tt.want {
				t.Fatalf("Marshal() = %q, want %q", string(got), tt.want)
			}
		})
	}
}

func TestMarshalRejectsUnsupportedKinds(t *testing.T) {
	tests := []struct {
		name string
		in   any
		want string
	}{
		{name: "chan", in: make(chan int), want: "rx: unsupported type: chan int"},
		{name: "func", in: func() {}, want: "rx: unsupported type: func()"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Marshal(tt.in)
			if err == nil {
				t.Fatal("expected error")
			}
			if err.Error() != tt.want {
				t.Fatalf("Marshal() error = %q, want %q", err.Error(), tt.want)
			}
		})
	}
}

func TestMarshalCompositeValues(t *testing.T) {
	t.Run("array round trip", func(t *testing.T) {
		in := [3]int{1, 2, 3}
		data, err := Marshal(in)
		if err != nil {
			t.Fatalf("Marshal() error = %v", err)
		}

		var got []int
		if err := idecode.Unmarshal(data, &got); err != nil {
			t.Fatalf("Unmarshal() error = %v", err)
		}
		want := []int{1, 2, 3}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("round trip = %#v, want %#v", got, want)
		}
	})

	t.Run("map with string keys", func(t *testing.T) {
		in := map[string]any{"b": 2, "a": 1}
		data, err := Marshal(in)
		if err != nil {
			t.Fatalf("Marshal() error = %v", err)
		}
		if string(data) != "+4b,1+2a,1:a" {
			t.Fatalf("Marshal() = %q, want %q", string(data), "+4b,1+2a,1:a")
		}

		var got map[string]int
		if err := idecode.Unmarshal(data, &got); err != nil {
			t.Fatalf("Unmarshal() error = %v", err)
		}
		want := map[string]int{"a": 1, "b": 2}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("round trip = %#v, want %#v", got, want)
		}
	})

	t.Run("interface concrete value", func(t *testing.T) {
		var in any = []string{"go", "rx"}
		data, err := Marshal(in)
		if err != nil {
			t.Fatalf("Marshal() error = %v", err)
		}

		var got []string
		if err := idecode.Unmarshal(data, &got); err != nil {
			t.Fatalf("Unmarshal() error = %v", err)
		}
		want := []string{"go", "rx"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("round trip = %#v, want %#v", got, want)
		}
	})
}

func TestMarshalNilCompositeValuesBecomeNull(t *testing.T) {
	var nilPtr *int
	var nilMap map[string]int
	var nilSlice []string

	tests := []struct {
		name string
		in   any
	}{
		{name: "pointer", in: nilPtr},
		{name: "map", in: nilMap},
		{name: "slice", in: nilSlice},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Marshal(tt.in)
			if err != nil {
				t.Fatalf("Marshal() error = %v", err)
			}
			if string(got) != "'n" {
				t.Fatalf("Marshal() = %q, want %q", string(got), "'n")
			}
		})
	}
}
