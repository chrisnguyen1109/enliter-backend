package types

type None struct{}

type (
	StringMap map[string]string
	IntMap    map[string]int
	BoolMap   map[string]bool
	AnyMap    map[string]any
)

var Empty = None{}
