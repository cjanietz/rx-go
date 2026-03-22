package path

import (
	"errors"
	"reflect"
	"testing"

	"github.com/cjanietz/rx-go/internal/wire"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		want    []Segment
		wantErr string
	}{
		{
			name: "simple segments",
			path: "/user/name",
			want: []Segment{{Text: "user"}, {Text: "name"}},
		},
		{
			name: "escaped slash",
			path: "/routes/~1dashboard~1projects/title",
			want: []Segment{{Text: "routes"}, {Text: "/dashboard/projects"}, {Text: "title"}},
		},
		{name: "empty", path: "", wantErr: "empty path"},
		{name: "missing slash", path: "user/name", wantErr: "path must start with '/'"},
		{name: "malformed escape", path: "/user/~2name", wantErr: "malformed escape"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.path)
			if tt.wantErr != "" {
				var invalid *InvalidPathError
				if !errors.As(err, &invalid) {
					t.Fatalf("Parse() error = %v, want InvalidPathError", err)
				}
				if invalid.Reason != tt.wantErr {
					t.Fatalf("reason = %q, want %q", invalid.Reason, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Parse() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestPathEval(t *testing.T) {
	tests := []struct {
		name  string
		data  string
		path  string
		want  string
		check func(*testing.T, error)
	}{
		{
			name: "object lookup",
			data: "alice,5name,4:d",
			path: "/name",
			want: "alice,5",
		},
		{
			name: "object then array",
			data: "+2+4+6;6scores,6:d",
			path: "/scores/1",
			want: "+4",
		},
		{
			name:  "missing key",
			data:  "alice,5name,4:d",
			path:  "/title",
			check: assertError[*PathNotFoundError](),
		},
		{
			name:  "out of range index",
			data:  "+2+4;4",
			path:  "/3",
			check: assertError[*PathNotFoundError](),
		},
		{
			name:  "index into scalar",
			data:  "alice,5",
			path:  "/0",
			check: assertError[*PathTypeError](),
		},
		{
			name:  "non numeric array segment",
			data:  "+2+4;4",
			path:  "/name",
			check: assertError[*PathTypeError](),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			segments, err := Parse(tt.path)
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			cursor, err := Eval([]byte(tt.data), tt.path, segments)
			if tt.check != nil {
				tt.check(t, err)
				return
			}
			if err != nil {
				t.Fatalf("Eval() error = %v", err)
			}
			got := tt.data[cursor.Left:cursor.Right]
			if got != tt.want {
				t.Fatalf("slice = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestEvalReturnsCursorSpan(t *testing.T) {
	data := []byte("alice,5name,4:d")
	segments, err := Parse("/name")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	cursor, err := Eval(data, "/name", segments)
	if err != nil {
		t.Fatalf("Eval() error = %v", err)
	}
	if cursor.Kind != wire.StringKind {
		t.Fatalf("kind = %v, want %v", cursor.Kind, wire.StringKind)
	}
	if cursor.Left != 0 || cursor.Right != 7 {
		t.Fatalf("span = [%d,%d), want [0,7)", cursor.Left, cursor.Right)
	}
}

func assertError[T error]() func(*testing.T, error) {
	return func(t *testing.T, err error) {
		t.Helper()
		var target T
		if !errors.As(err, &target) {
			t.Fatalf("error = %v, want %T", err, target)
		}
	}
}
