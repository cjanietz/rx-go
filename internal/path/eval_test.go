package path

import (
	"errors"
	"testing"

	"github.com/cjanietz/rx-go/internal/wire"
)

func TestEvalNestedSpan(t *testing.T) {
	data := []byte("+2+4+6;6scores,6:gdetails,7:r")
	segments, err := Parse("/details/scores/2")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	cursor, err := Eval(data, "/details/scores/2", segments)
	if err != nil {
		t.Fatalf("Eval() error = %v", err)
	}
	if cursor.Kind != wire.IntKind {
		t.Fatalf("kind = %v, want %v", cursor.Kind, wire.IntKind)
	}
	if got := string(data[cursor.Left:cursor.Right]); got != "+6" {
		t.Fatalf("slice = %q, want %q", got, "+6")
	}
	if cursor.Left != 4 || cursor.Right != 6 {
		t.Fatalf("span = [%d,%d), want [4,6)", cursor.Left, cursor.Right)
	}
}

func TestEvalUsesLiteralNumericObjectKeys(t *testing.T) {
	data := []byte("alice,50,1:a")
	segments, err := Parse("/0")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	cursor, err := Eval(data, "/0", segments)
	if err != nil {
		t.Fatalf("Eval() error = %v", err)
	}
	if got := string(data[cursor.Left:cursor.Right]); got != "alice,5" {
		t.Fatalf("slice = %q, want %q", got, "alice,5")
	}
}

func TestEvalErrors(t *testing.T) {
	tests := []struct {
		name  string
		data  string
		path  string
		check func(*testing.T, error)
	}{
		{
			name: "non numeric array segment",
			data: "+2+4;4",
			path: "/name",
			check: func(t *testing.T, err error) {
				t.Helper()
				var target *PathTypeError
				if !errors.As(err, &target) {
					t.Fatalf("error = %v, want %T", err, target)
				}
				if target.Want != "array index" {
					t.Fatalf("Want = %q, want %q", target.Want, "array index")
				}
				if target.Container != wire.ArrayKind {
					t.Fatalf("Container = %v, want %v", target.Container, wire.ArrayKind)
				}
			},
		},
		{
			name:  "out of range index",
			data:  "+2+4;4",
			path:  "/3",
			check: assertEvalError[*PathNotFoundError](),
		},
		{
			name:  "scalar traversal",
			data:  "alice,5",
			path:  "/name",
			check: assertEvalError[*PathTypeError](),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			segments, err := Parse(tt.path)
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			_, err = Eval([]byte(tt.data), tt.path, segments)
			tt.check(t, err)
		})
	}
}

func assertEvalError[T error]() func(*testing.T, error) {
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
