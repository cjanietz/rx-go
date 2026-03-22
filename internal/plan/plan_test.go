package plan

import (
	"reflect"
	"testing"
)

func TestBuildEmbeddedFields(t *testing.T) {
	type Embedded struct {
		ID int
	}
	type Outer struct {
		Embedded
		Name string
	}

	pln, err := Build(reflect.TypeOf(Outer{}))
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	idx, ok := pln.Exact["ID"]
	if !ok {
		t.Fatal("missing promoted field ID")
	}
	if got := pln.Fields[idx].Index; !reflect.DeepEqual(got, []int{0, 0}) {
		t.Fatalf("ID index = %v, want %v", got, []int{0, 0})
	}

	idx, ok = pln.Exact["Name"]
	if !ok {
		t.Fatal("missing direct field Name")
	}
	if got := pln.Fields[idx].Index; !reflect.DeepEqual(got, []int{1}) {
		t.Fatalf("Name index = %v, want %v", got, []int{1})
	}
}

func TestBuildDominantFieldTaggedWins(t *testing.T) {
	type Left struct {
		Value string
	}
	type Right struct {
		Value string `rx:"Value"`
	}
	type Outer struct {
		Left
		Right
	}

	pln, err := Build(reflect.TypeOf(Outer{}))
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	idx, ok := pln.Exact["Value"]
	if !ok {
		t.Fatal("missing dominant field")
	}
	field := pln.Fields[idx]
	if !field.Tagged {
		t.Fatal("Tagged = false, want true")
	}
	if got := field.Index; !reflect.DeepEqual(got, []int{1, 0}) {
		t.Fatalf("Index = %v, want %v", got, []int{1, 0})
	}
}

func TestBuildDominantFieldAmbiguousDropped(t *testing.T) {
	type Left struct {
		Value string
	}
	type Right struct {
		Value string
	}
	type Outer struct {
		Left
		Right
	}

	pln, err := Build(reflect.TypeOf(Outer{}))
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	if _, ok := pln.Exact["Value"]; ok {
		t.Fatal("ambiguous field should not have exact match")
	}
	if _, ok := pln.Folded["value"]; ok {
		t.Fatal("ambiguous field should not have folded match")
	}
}

func TestLoadCachesPlan(t *testing.T) {
	type Sample struct {
		Name string
	}

	first, err := Load(reflect.TypeOf(Sample{}))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	second, err := Load(reflect.TypeOf(Sample{}))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if first != second {
		t.Fatal("Load() did not return cached plan")
	}
}

func TestBuildPreservesEncodeVisibleTagOptions(t *testing.T) {
	type Sample struct {
		DisplayName string `rx:"name,omitempty"`
	}

	pln, err := Build(reflect.TypeOf(Sample{}))
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	idx, ok := pln.Exact["name"]
	if !ok {
		t.Fatal("missing renamed field")
	}

	field := pln.Fields[idx]
	if field.RXName != "name" {
		t.Fatalf("RXName = %q, want %q", field.RXName, "name")
	}
	if !field.TagOptions.Options["omitempty"] {
		t.Fatalf("TagOptions = %#v, want omitempty preserved", field.TagOptions)
	}
}
