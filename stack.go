package goui

type StackView struct {
	kind     string
	children []View
	style    Style
}

func VStack(children ...View) StackView {
	return StackView{
		kind:     "VStack",
		children: children,
	}
}

func HStack(children ...View) StackView {
	return StackView{
		kind:     "HStack",
		children: children,
	}
}

func (s StackView) Padding(value int) StackView {
	s.style.Padding = value
	return s
}

func (s StackView) Spacing(value int) StackView {
	s.style.Spacing = value
	return s
}

func (s StackView) Node() Node {
	children := make([]Node, 0, len(s.children))

	for _, child := range s.children {
		children = append(children, child.Node())
	}

	return Node{
		Type:     s.kind,
		Style:    s.style,
		Children: children,
	}
}
