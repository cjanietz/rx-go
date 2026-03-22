package encode

import (
	"reflect"
	"testing"

	idecode "github.com/cjanietz/rx-go/internal/decode"
)

func TestMarshalRoundTripInternal(t *testing.T) {
	type tagged struct {
		Name    string `rx:"name"`
		Count   int    `rx:"count,omitempty"`
		Ignored string `rx:"-"`
	}

	tests := []struct {
		name string
		in   any
		out  any
		want any
	}{
		{name: "scalar", in: 42, out: new(int), want: 42},
		{name: "slice", in: []int{1, 2, 3}, out: new([]int), want: []int{1, 2, 3}},
		{name: "map", in: map[string]int{"b": 2, "a": 1}, out: new(map[string]int), want: map[string]int{"a": 1, "b": 2}},
		{name: "tagged struct", in: tagged{Name: "alice", Ignored: "secret"}, out: new(tagged), want: tagged{Name: "alice"}},
		{name: "omitempty struct", in: tagged{Name: "alice", Count: 2}, out: new(tagged), want: tagged{Name: "alice", Count: 2}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := Marshal(tt.in)
			if err != nil {
				t.Fatalf("Marshal() error = %v", err)
			}

			if err := idecode.Unmarshal(data, tt.out); err != nil {
				t.Fatalf("Unmarshal() error = %v", err)
			}

			got := reflect.ValueOf(tt.out).Elem().Interface()
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("round trip = %#v, want %#v", got, tt.want)
			}
		})
	}
}
