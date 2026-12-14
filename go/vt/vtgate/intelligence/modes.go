package intelligence

type Mode uint8

const (
	Disabled Mode = iota
	Observe
	Enforce
)
