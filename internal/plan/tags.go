package plan

import (
	"reflect"
	"strings"
)

type TagOptions struct {
	Name    string
	Ignore  bool
	Options map[string]bool
	Raw     string
}

func ParseTag(tag reflect.StructTag) TagOptions {
	raw, ok := tag.Lookup("rx")
	if !ok {
		return TagOptions{}
	}

	parsed := TagOptions{Raw: raw}
	parts := strings.Split(raw, ",")
	if len(parts) > 0 {
		parsed.Name = parts[0]
		if parts[0] == "-" {
			parsed.Name = ""
			parsed.Ignore = true
		}
	}

	for _, option := range parts[1:] {
		if option == "" {
			continue
		}
		if parsed.Options == nil {
			parsed.Options = make(map[string]bool)
		}
		parsed.Options[option] = true
	}

	return parsed
}
