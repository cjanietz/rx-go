package wire

import (
	"fmt"
	"math"
)

func Read(c *Cursor, limits Limits) error {
	if c == nil {
		return fmt.Errorf("rx: nil cursor")
	}
	if c.Right < 0 || c.Right > len(c.Data) {
		return fmt.Errorf("rx: cursor right out of bounds")
	}

	tagPos, tag, err := peekTag(c.Data, c.Right)
	if err != nil {
		return err
	}

	c.Left = tagPos
	c.Kind = InvalidKind
	c.Value = 0
	c.Float = 0
	c.IndexWidth = 0
	c.IndexCount = 0
	c.SchemaOffset = 0

	if tag == '\'' {
		nameLen := c.Right - tagPos - 1
		if nameLen == 1 {
			switch c.Data[tagPos+1] {
			case 't':
				c.Kind = TrueKind
				return nil
			case 'f':
				c.Kind = FalseKind
				return nil
			case 'n':
				c.Kind = NullKind
				return nil
			case 'u':
				c.Kind = UndefinedKind
				return nil
			}
		}
		if nameLen == 3 {
			name := string(c.Data[tagPos+1 : c.Right])
			switch name {
			case "inf":
				c.Kind = FloatKind
				c.Float = math.Inf(1)
				return nil
			case "nif":
				c.Kind = FloatKind
				c.Float = math.Inf(-1)
				return nil
			case "nan":
				c.Kind = FloatKind
				c.Float = math.NaN()
				return nil
			}
		}
		c.Kind = RefKind
		c.Value = int64(nameLen)
		return nil
	}

	b64, err := b64Read(c.Data, tagPos+1, c.Right)
	if err != nil {
		return err
	}

	switch tag {
	case '+':
		c.Kind = IntKind
		c.Value = fromZigZag(b64)
		return nil
	case '*':
		exp := fromZigZag(b64)
		right := c.Right
		c.Right = tagPos
		if err := Read(c, limits); err != nil {
			return err
		}
		if c.Kind != IntKind {
			return fmt.Errorf("rx: decimal base is not integer")
		}
		c.Right = right
		c.Kind = FloatKind
		c.Float = float64(c.Value) * math.Pow10(int(exp))
		return nil
	case ',':
		c.Left = tagPos - int(b64)
		if c.Left < 0 {
			return fmt.Errorf("rx: string span out of bounds")
		}
		c.Kind = StringKind
		c.Value = b64
		return nil
	case ':':
		return readObject(c, tagPos, b64, limits)
	case ';':
		return readArray(c, tagPos, b64, limits)
	case '^':
		target := tagPos - int(b64)
		if target < 0 {
			return fmt.Errorf("rx: pointer target out of bounds")
		}
		c.Kind = PointerKind
		c.Value = int64(target)
		return nil
	case '.':
		c.Left = tagPos - int(b64)
		if c.Left < 0 {
			return fmt.Errorf("rx: chain span out of bounds")
		}
		c.Kind = ChainKind
		c.Value = int64(tagPos)
		return nil
	default:
		return fmt.Errorf("rx: unknown tag %q", tag)
	}
}

func readObject(c *Cursor, tagPos int, span int64, limits Limits) error {
	left := tagPos - int(span)
	if left < 0 {
		return fmt.Errorf("rx: object span out of bounds")
	}
	content := tagPos

	if content > left {
		innerLeft, innerTag, err := peekTag(c.Data, content)
		if err == nil && (innerTag == '\'' || innerTag == '^') {
			isSchema := innerTag == '\''
			if innerTag == '^' {
				delta, err := b64Read(c.Data, innerLeft+1, content)
				if err != nil {
					return err
				}
				target := innerLeft - int(delta)
				if target < 0 {
					return fmt.Errorf("rx: schema pointer out of bounds")
				}
				targetLeft, targetTag, err := peekTag(c.Data, target)
				if err == nil {
					isSchema = targetTag == ':' || targetTag == ';'
					_ = targetLeft
				}
			}
			if isSchema {
				c.SchemaOffset = content
				content = innerLeft
			}
		}
	}

	if content > left {
		innerLeft, innerTag, err := peekTag(c.Data, content)
		if err == nil && innerTag == '#' {
			packed, err := b64Read(c.Data, innerLeft+1, content)
			if err != nil {
				return err
			}
			width := int(packed&0b111) + 1
			count := int(packed >> 3)
			if limits.MaxIndexWidth > 0 && width > limits.MaxIndexWidth {
				return fmt.Errorf("rx: index width %d exceeds limit", width)
			}
			content = innerLeft - width*count
			if content < left {
				return fmt.Errorf("rx: object index out of bounds")
			}
			c.IndexWidth = width
			c.IndexCount = count
		}
	}

	c.Left = left
	c.Kind = ObjectKind
	c.Value = int64(content)
	return nil
}

func readArray(c *Cursor, tagPos int, span int64, limits Limits) error {
	left := tagPos - int(span)
	if left < 0 {
		return fmt.Errorf("rx: array span out of bounds")
	}
	content := tagPos

	if content > left {
		innerLeft, innerTag, err := peekTag(c.Data, content)
		if err == nil && innerTag == '#' {
			packed, err := b64Read(c.Data, innerLeft+1, content)
			if err != nil {
				return err
			}
			width := int(packed&0b111) + 1
			count := int(packed >> 3)
			if limits.MaxIndexWidth > 0 && width > limits.MaxIndexWidth {
				return fmt.Errorf("rx: index width %d exceeds limit", width)
			}
			content = innerLeft - width*count
			if content < left {
				return fmt.Errorf("rx: array index out of bounds")
			}
			c.IndexWidth = width
			c.IndexCount = count
		}
	}

	c.Left = left
	c.Kind = ArrayKind
	c.Value = int64(content)
	return nil
}

func peekTag(data []byte, right int) (int, byte, error) {
	offset := right
	for offset > 0 && isB64(data[offset-1]) {
		offset--
	}
	if offset == 0 {
		return 0, 0, fmt.Errorf("rx: no tag found")
	}
	tagPos := offset - 1
	return tagPos, data[tagPos], nil
}
