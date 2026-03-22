package wire

type Limits struct {
	MaxDepth      int
	MaxIndexWidth int
}

func DefaultLimits() Limits {
	return Limits{
		MaxDepth:      256,
		MaxIndexWidth: 8,
	}
}
