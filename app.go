package goui

import "fmt"

// ViewBuilder is a function that builds the current UI tree.
type ViewBuilder func() View

// App owns the root view builder, state lifecycle, and renderer.
type App struct {
	title    string
	builder  ViewBuilder
	renderer Renderer
	dirty    bool
	tree     Node
}

// NewApp creates a new Goui app.
func NewApp(title string, builder ViewBuilder, renderer Renderer) *App {
	if renderer == nil {
		renderer = NewPrintRenderer()
	}

	return &App{
		title:    title,
		builder:  builder,
		renderer: renderer,
		dirty:    true,
	}
}

// Title returns the app title.
func (a *App) Title() string {
	return a.title
}

// MarkDirty tells the app the UI needs to be rebuilt.
func (a *App) MarkDirty() {
	a.dirty = true
}

// Render rebuilds, lays out, and renders the current view tree.
func (a *App) Render() {
	if !a.dirty {
		return
	}

	a.Build()

	fmt.Println("Goui render:")
	a.renderer.Render(a.tree)
}

// Build rebuilds and lays out the current view tree without forcing terminal output.
func (a *App) Build() Node {
	a.tree = a.builder().Node()
	Layout(&a.tree, 0, 0, defaultStackWidth)
	a.dirty = false
	return a.tree
}

// Tree returns the last rendered tree.
func (a *App) Tree() Node {
	return a.tree
}

// Click simulates clicking the first button with matching text.
//
// This is useful for tests, but later real renderers will use ClickAt.
func (a *App) Click(text string) bool {
	if a.dirty {
		a.Render()
	}

	button, ok := findButtonByText(&a.tree, text)
	if !ok {
		fmt.Println("Button not found:", text)
		return false
	}

	if button.OnClick == nil {
		fmt.Println("Button has no action:", text)
		return false
	}

	fmt.Println("Click:", text)
	button.OnClick()
	return true
}

// ClickAt simulates a mouse click at screen coordinates.
//
// This is the important bridge toward real GUI backends.
// Later Gio will give us x,y mouse coordinates and call this method.
func (a *App) ClickAt(x, y int) bool {
	if a.dirty {
		a.Render()
	}

	node, ok := findClickableAt(&a.tree, x, y)
	if !ok {
		fmt.Printf("No clickable node at (%d,%d)\n", x, y)
		return false
	}

	if node.OnClick == nil {
		fmt.Printf("Node at (%d,%d) has no click action\n", x, y)
		return false
	}

	fmt.Printf("ClickAt (%d,%d): %s %q\n", x, y, node.Type, node.Text)

	node.OnClick()
	return true
}

func findButtonByText(node *Node, text string) (*Node, bool) {
	if node.Type == "Button" && node.Text == text {
		return node, true
	}

	for i := range node.Children {
		child := &node.Children[i]

		if found, ok := findButtonByText(child, text); ok {
			return found, true
		}
	}

	return nil, false
}

// findClickableAt finds the deepest clickable node containing x,y.
//
// We search children first because child nodes sit inside parent nodes.
// If we checked parent first, VStack could capture the click before Button.
func findClickableAt(node *Node, x, y int) (*Node, bool) {
	if !node.Rect.Contains(x, y) {
		return nil, false
	}

	for i := range node.Children {
		child := &node.Children[i]

		if found, ok := findClickableAt(child, x, y); ok {
			return found, true
		}
	}

	if node.OnClick != nil {
		return node, true
	}

	return nil, false
}
