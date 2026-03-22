package plan

import (
	"fmt"
	"reflect"
	"strings"
)

type FieldPlan struct {
	GoName     string
	RXName     string
	Index      []int
	Type       reflect.Type
	Tagged     bool
	Ignore     bool
	Depth      int
	TagOptions TagOptions
}

type TypePlan struct {
	Type   reflect.Type
	Fields []FieldPlan
	Exact  map[string]int
	Folded map[string]int
}

func Build(t reflect.Type) (*TypePlan, error) {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return nil, fmt.Errorf("rx: plan requires struct type: %s", t)
	}

	seen := map[reflect.Type]bool{t: true}
	rawFields := collectFields(t, nil, 0, seen)
	selected := make([]FieldPlan, 0, len(rawFields))
	exact := make(map[string]int)
	folded := make(map[string]int)

	groups := make(map[string][]FieldPlan)
	order := make([]string, 0, len(rawFields))
	for _, field := range rawFields {
		if _, ok := groups[field.RXName]; !ok {
			order = append(order, field.RXName)
		}
		groups[field.RXName] = append(groups[field.RXName], field)
	}

	for _, name := range order {
		field, ok := dominantField(groups[name])
		if !ok {
			continue
		}
		idx := len(selected)
		selected = append(selected, field)
		exact[name] = idx
		lower := strings.ToLower(name)
		if _, ok := folded[lower]; !ok {
			folded[lower] = idx
		}
	}

	return &TypePlan{
		Type:   t,
		Fields: selected,
		Exact:  exact,
		Folded: folded,
	}, nil
}

func collectFields(t reflect.Type, prefix []int, depth int, seen map[reflect.Type]bool) []FieldPlan {
	fields := make([]FieldPlan, 0, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		index := appendIndex(prefix, i)

		if field.Anonymous {
			embedded := field.Type
			for embedded.Kind() == reflect.Pointer {
				embedded = embedded.Elem()
			}
			if embedded.Kind() == reflect.Struct && !seen[embedded] {
				seen[embedded] = true
				fields = append(fields, collectFields(embedded, index, depth+1, seen)...)
				delete(seen, embedded)
				continue
			}
		}

		if !field.IsExported() {
			continue
		}

		tag := ParseTag(field.Tag)
		_, tagged := field.Tag.Lookup("rx")
		if tag.Ignore {
			continue
		}

		rxName := field.Name
		if tag.Name != "" {
			rxName = tag.Name
		}

		fields = append(fields, FieldPlan{
			GoName:     field.Name,
			RXName:     rxName,
			Index:      index,
			Type:       field.Type,
			Tagged:     tagged,
			Depth:      depth,
			TagOptions: tag,
		})
	}

	return fields
}

func dominantField(fields []FieldPlan) (FieldPlan, bool) {
	if len(fields) == 0 {
		return FieldPlan{}, false
	}

	depth := fields[0].Depth
	for _, field := range fields[1:] {
		if field.Depth < depth {
			depth = field.Depth
		}
	}

	candidates := make([]FieldPlan, 0, len(fields))
	for _, field := range fields {
		if field.Depth == depth {
			candidates = append(candidates, field)
		}
	}

	hasTagged := false
	for _, field := range candidates {
		if field.Tagged {
			hasTagged = true
			break
		}
	}
	if hasTagged {
		filtered := candidates[:0]
		for _, field := range candidates {
			if field.Tagged {
				filtered = append(filtered, field)
			}
		}
		candidates = filtered
	}

	if len(candidates) != 1 {
		return FieldPlan{}, false
	}
	return candidates[0], true
}

func appendIndex(prefix []int, value int) []int {
	index := make([]int, len(prefix)+1)
	copy(index, prefix)
	index[len(prefix)] = value
	return index
}
