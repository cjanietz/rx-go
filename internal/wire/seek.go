package wire

import "fmt"

func CollectChildren(container Cursor, limits Limits) ([]int, error) {
	if container.Kind != ArrayKind {
		return nil, fmt.Errorf("rx: not an array")
	}
	right := int(container.Value)
	var offsets []int
	for right > container.Left {
		offsets = append(offsets, right)
		child := Cursor{Data: container.Data, Right: right}
		if err := Read(&child, limits); err != nil {
			return nil, err
		}
		right = child.Left
	}
	for i, j := 0, len(offsets)-1; i < j; i, j = i+1, j-1 {
		offsets[i], offsets[j] = offsets[j], offsets[i]
	}
	return offsets, nil
}

func SeekChild(container Cursor, index int, limits Limits) (Cursor, error) {
	offsets, err := CollectChildren(container, limits)
	if err != nil {
		return Cursor{}, err
	}
	if index < 0 || index >= len(offsets) {
		return Cursor{}, fmt.Errorf("rx: child index %d out of range", index)
	}
	child := Cursor{Data: container.Data, Right: offsets[index]}
	if err := Read(&child, limits); err != nil {
		return Cursor{}, err
	}
	return child, nil
}

func FindKey(container Cursor, target []byte, limits Limits) (Cursor, bool, error) {
	if container.Kind != ObjectKind {
		return Cursor{}, false, nil
	}
	right := int(container.Value)
	for right > container.Left {
		key := Cursor{Data: container.Data, Right: right}
		if err := Read(&key, limits); err != nil {
			return Cursor{}, false, err
		}
		resolved, err := ResolveString(key, limits)
		if err != nil {
			return Cursor{}, false, err
		}
		value := Cursor{Data: container.Data, Right: key.Left}
		if err := Read(&value, limits); err != nil {
			return Cursor{}, false, err
		}
		if resolved == string(target) {
			return value, true, nil
		}
		right = value.Left
	}
	return Cursor{}, false, nil
}
