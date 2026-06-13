package goui

import (
	"fmt"
	"strings"
)

// PrintRenderer renders the view tree into the terminal.
//
// This is our development renderer.
// Later GioRenderer will render the same tree into a real window.
type PrintRenderer struct{}

// NewPrintRenderer creates a console renderer.
func NewPrintRenderer() *PrintRenderer {
	return &PrintRenderer{}
}

// Render prints the node tree.
func (r *PrintRenderer) Render(node Node) {
	printNode(node, 0)
}

func printNode(node Node, depth int) {
	indent := strings.Repeat("  ", depth)

	fmt.Printf(
		"%s%s rect=(%d,%d,%d,%d)",
		indent,
		node.Type,
		node.Rect.X,
		node.Rect.Y,
		node.Rect.Width,
		node.Rect.Height,
	)

	if node.Text != "" {
		fmt.Printf(" %q", node.Text)
	}

	if node.Style.FontSize != 0 {
		fmt.Printf(" fontSize=%d", node.Style.FontSize)
	}

	if node.Style.Bold {
		fmt.Print(" bold=true")
	}

	if node.Style.Padding != 0 {
		fmt.Printf(" padding=%d", node.Style.Padding)
	}

	if node.Style.Spacing != 0 {
		fmt.Printf(" spacing=%d", node.Style.Spacing)
	}

	fmt.Println()

	for _, child := range node.Children {
		printNode(child, depth+1)
	}
}
