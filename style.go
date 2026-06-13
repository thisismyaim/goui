package goui

type Style struct {
	Padding  int
	Spacing  int
	FontSize int
	Bold     bool
}

type StyledView[T any] struct {
	Value T
}
