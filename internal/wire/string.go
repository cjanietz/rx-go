package wire

import "fmt"

func ReadString(c Cursor) (string, error) {
	start := c.Left
	if c.Kind == RefKind {
		start++
	}
	end := start + int(c.Value)
	if start < 0 || end > len(c.Data) {
		return "", fmt.Errorf("rx: string span out of bounds")
	}
	return string(c.Data[start:end]), nil
}

func ResolveString(c Cursor, limits Limits) (string, error) {
	for c.Kind == PointerKind {
		c.Right = int(c.Value)
		if err := Read(&c, limits); err != nil {
			return "", err
		}
	}

	switch c.Kind {
	case StringKind, RefKind:
		return ReadString(c)
	case ChainKind:
		var out []byte
		right := int(c.Value)
		for right > c.Left {
			child := Cursor{Data: c.Data, Right: right}
			if err := Read(&child, limits); err != nil {
				return "", err
			}
			part, err := ResolveString(child, limits)
			if err != nil {
				return "", err
			}
			out = append(out, part...)
			right = child.Left
		}
		return string(out), nil
	default:
		return "", fmt.Errorf("rx: value is not string-like")
	}
}

func PrepareKey(s string) []byte {
	return []byte(s)
}
