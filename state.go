package goui

// StateValue stores a mutable value used by the UI.
//
// This is inspired by SwiftUI's @State,
// but adapted to Go:
//
//	count := goui.State(0)
//	count.Get()
//	count.Set(1)
type StateValue[T any] struct {
	value     T
	listeners []func(T)
}

// State creates a new state value.
func State[T any](initial T) *StateValue[T] {
	return &StateValue[T]{
		value: initial,
	}
}

// Get returns the current state value.
func (s *StateValue[T]) Get() T {
	return s.value
}

// Set updates the state value and notifies listeners.
func (s *StateValue[T]) Set(value T) {
	s.value = value

	for _, listener := range s.listeners {
		listener(value)
	}
}

// OnChange registers a listener that runs whenever state changes.
func (s *StateValue[T]) OnChange(listener func(T)) {
	s.listeners = append(s.listeners, listener)
}

// BindApp connects this state to an app.
//
// Whenever this state changes, the app becomes dirty and re-renders.
func (s *StateValue[T]) BindApp(app *App) {
	s.OnChange(func(T) {
		app.MarkDirty()
		app.Render()
	})
}
