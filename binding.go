package goui

// Binding connects a UI control to a mutable value.
//
// TextField, Toggle, Slider, etc. will use this later.
type Binding[T any] struct {
	get func() T
	set func(T)
}

// Bind creates a binding from a StateValue.
func Bind[T any](state *StateValue[T]) Binding[T] {
	return Binding[T]{
		get: state.Get,
		set: state.Set,
	}
}

// Get reads the current binding value.
func (b Binding[T]) Get() T {
	return b.get()
}

// Set writes a new binding value.
func (b Binding[T]) Set(value T) {
	b.set(value)
}
