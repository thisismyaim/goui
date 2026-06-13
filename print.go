package goui

// Print is a helper function for quick debugging.
//
// It uses PrintRenderer internally.
func Print(view View) {
	node := view.Node()
	Layout(&node, 0, 0, defaultStackWidth)

	renderer := NewPrintRenderer()
	renderer.Render(node)
}
