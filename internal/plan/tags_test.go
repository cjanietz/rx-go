package plan

import (
	"reflect"
	"testing"
)

func TestParseTagName(t *testing.T) {
	got := ParseTag(reflect.StructTag(`rx:"name"`))

	if got.Name != "name" {
		t.Fatalf("Name = %q, want %q", got.Name, "name")
	}
	if got.Ignore {
		t.Fatal("Ignore = true, want false")
	}
	if len(got.Options) != 0 {
		t.Fatalf("Options = %v, want empty", got.Options)
	}
}

func TestParseTagIgnore(t *testing.T) {
	got := ParseTag(reflect.StructTag(`rx:"-"`))

	if !got.Ignore {
		t.Fatal("Ignore = false, want true")
	}
	if got.Name != "" {
		t.Fatalf("Name = %q, want empty", got.Name)
	}
	if len(got.Options) != 0 {
		t.Fatalf("Options = %v, want empty", got.Options)
	}
}

func TestParseTagOptions(t *testing.T) {
	got := ParseTag(reflect.StructTag(`rx:",omitempty,string"`))

	if got.Name != "" {
		t.Fatalf("Name = %q, want empty", got.Name)
	}
	if got.Ignore {
		t.Fatal("Ignore = true, want false")
	}
	if !got.Options["omitempty"] {
		t.Fatal("omitempty option missing")
	}
	if !got.Options["string"] {
		t.Fatal("string option missing")
	}
	if len(got.Options) != 2 {
		t.Fatalf("Options = %v, want 2 entries", got.Options)
	}
}
