package path

import "strconv"

type Segment struct {
	Text string
}

type InvalidPathError struct {
	Path   string
	Reason string
}

func (e *InvalidPathError) Error() string {
	if e == nil {
		return "rx: invalid path"
	}
	if e.Reason == "" {
		return "rx: invalid path " + strconv.Quote(e.Path)
	}
	return "rx: invalid path " + strconv.Quote(e.Path) + ": " + e.Reason
}

func Parse(path string) ([]Segment, error) {
	if path == "" {
		return nil, &InvalidPathError{Path: path, Reason: "empty path"}
	}
	if path[0] != '/' {
		return nil, &InvalidPathError{Path: path, Reason: "path must start with '/'"}
	}

	raw := split(path[1:])
	segments := make([]Segment, 0, len(raw))
	for _, part := range raw {
		decoded, err := decodeSegment(path, part)
		if err != nil {
			return nil, err
		}
		segments = append(segments, Segment{Text: decoded})
	}
	return segments, nil
}

func split(path string) []string {
	parts := []string{""}
	for i := 0; i < len(path); i++ {
		if path[i] == '/' {
			parts = append(parts, "")
			continue
		}
		parts[len(parts)-1] += string(path[i])
	}
	return parts
}

func decodeSegment(path, segment string) (string, error) {
	decoded := make([]byte, 0, len(segment))
	for i := 0; i < len(segment); i++ {
		if segment[i] != '~' {
			decoded = append(decoded, segment[i])
			continue
		}
		if i+1 >= len(segment) {
			return "", &InvalidPathError{Path: path, Reason: "malformed escape"}
		}
		switch segment[i+1] {
		case '0':
			decoded = append(decoded, '~')
		case '1':
			decoded = append(decoded, '/')
		default:
			return "", &InvalidPathError{Path: path, Reason: "malformed escape"}
		}
		i++
	}
	return string(decoded), nil
}
