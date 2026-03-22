package decode

import "testing"

func TestStructExactCasePreferred(t *testing.T) {
	type target struct {
		Name  string
		Alias string `rx:"name"`
	}

	var dst target
	err := Unmarshal([]byte("exact,5Name,4:9"), &dst)
	if err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if dst.Name != "exact" {
		t.Fatalf("Name = %q, want %q", dst.Name, "exact")
	}
	if dst.Alias != "" {
		t.Fatalf("Alias = %q, want empty string", dst.Alias)
	}
}

func TestStructTaggedFieldWins(t *testing.T) {
	type tagged struct {
		Value string `rx:"name"`
	}
	type plain struct {
		Name string
	}
	type target struct {
		tagged
		plain
	}

	var dst target
	err := Unmarshal([]byte("tagged,6name,4:a"), &dst)
	if err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if dst.Value != "tagged" {
		t.Fatalf("Value = %q, want %q", dst.Value, "tagged")
	}
	if dst.Name != "" {
		t.Fatalf("Name = %q, want empty string", dst.Name)
	}
}

func TestStructAmbiguousFieldsIgnored(t *testing.T) {
	type first struct {
		Value string `rx:"name"`
	}
	type second struct {
		Value string `rx:"name"`
	}
	type target struct {
		first
		second
	}

	var dst target
	err := Unmarshal([]byte("ignored,7name,4:b"), &dst)
	if err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if dst.first.Value != "" || dst.second.Value != "" {
		t.Fatalf("got %#v, want both ambiguous fields left untouched", dst)
	}
}

func TestStructDuplicateKeysLastWins(t *testing.T) {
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

func TestStructUnknownKeysIgnored(t *testing.T) {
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
