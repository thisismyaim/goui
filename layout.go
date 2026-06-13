package goui

const (
	defaultTextHeight   = 20
	defaultButtonHeight = 24
	defaultStackWidth   = 300
)

// Layout assigns rectangles to every node.
//
// This is a very simple layout engine for now.
// Later we will replace these hardcoded sizes with real measuring.
func Layout(node *Node, x, y, width int) {
	switch node.Type {
	case "Text":
		layoutText(node, x, y, width)

	case "Button":
		layoutButton(node, x, y, width)

	case "VStack":
		layoutVStack(node, x, y, width)

	case "HStack":
		layoutHStack(node, x, y, width)

	default:
		node.Rect = Rect{
			X:      x,
			Y:      y,
			Width:  width,
			Height: defaultTextHeight,
		}
	}
}

func layoutText(node *Node, x, y, width int) {
	height := defaultTextHeight

	if node.Style.FontSize > 0 {
		height = node.Style.FontSize
	}

	node.Rect = Rect{
		X:      x,
		Y:      y,
		Width:  width,
		Height: height,
	}
}

func layoutButton(node *Node, x, y, width int) {
	height := defaultButtonHeight

	if node.Style.FontSize > defaultButtonHeight {
		height = node.Style.FontSize + 8
	}

	node.Rect = Rect{
		X:      x,
		Y:      y,
		Width:  width,
		Height: height,
	}
}

func layoutVStack(node *Node, x, y, width int) {
	padding := node.Style.Padding
	spacing := node.Style.Spacing

	contentX := x + padding
	contentY := y + padding
	contentWidth := width - padding*2

	currentY := contentY
	totalHeight := padding * 2

	for i := range node.Children {
		child := &node.Children[i]

		Layout(child, contentX, currentY, contentWidth)

		currentY += child.Rect.Height
		totalHeight += child.Rect.Height

		if i < len(node.Children)-1 {
			currentY += spacing
			totalHeight += spacing
		}
	}

	node.Rect = Rect{
		X:      x,
		Y:      y,
		Width:  width,
		Height: totalHeight,
	}
}

func layoutHStack(node *Node, x, y, width int) {
	padding := node.Style.Padding
	spacing := node.Style.Spacing

	contentX := x + padding
	contentY := y + padding
	contentWidth := width - padding*2

	childCount := len(node.Children)
	if childCount == 0 {
		node.Rect = Rect{
			X:      x,
			Y:      y,
			Width:  width,
			Height: padding * 2,
		}
		return
	}

	totalSpacing := spacing * (childCount - 1)
	childWidth := (contentWidth - totalSpacing) / childCount

	currentX := contentX
	maxHeight := 0

	for i := range node.Children {
		child := &node.Children[i]

		Layout(child, currentX, contentY, childWidth)

		currentX += childWidth + spacing

		if child.Rect.Height > maxHeight {
			maxHeight = child.Rect.Height
		}
	}

	node.Rect = Rect{
		X:      x,
		Y:      y,
		Width:  width,
		Height: maxHeight + padding*2,
	}
}
