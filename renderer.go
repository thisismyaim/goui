package goui

// Renderer is the interface every rendering backend must implement.
//
// Current backend:
//   - PrintRenderer
//
// Future backends:
//   - GioRenderer
//   - MetalRenderer
//   - WebRenderer
//   - SkiaRenderer
type Renderer interface {
	Render(node Node)
}
