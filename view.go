package goui

// View is the main interface every UI component must implement.
//
// Text, Button, VStack, HStack, etc. are all Views.
type View interface {
	Node() Node
}

// Node is the internal View Tree representation.
//
// User writes:
//
//	goui.VStack(
//	    goui.Text("Hello"),
//	    goui.Button("Save", func() {}),
//	)
//
// Internally it becomes a tree of Nodes.
type Node struct {
	Type     string
	Text     string
	Style    Style
	Rect     Rect
	Children []Node
	OnClick  func()
}
