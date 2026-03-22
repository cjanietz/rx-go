package wire

type Kind uint8

const (
	InvalidKind Kind = iota
	IntKind
	FloatKind
	StringKind
	RefKind
	TrueKind
	FalseKind
	NullKind
	UndefinedKind
	ArrayKind
	ObjectKind
	PointerKind
	ChainKind
)

type Cursor struct {
	Data         []byte
	Left         int
	Right        int
	Kind         Kind
	Value        int64
	Float        float64
	IndexWidth   int
	IndexCount   int
	SchemaOffset int
}
