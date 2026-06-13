package goui

type ButtonView struct {
	title  string
	action func()
	style  Style
}

func Button(title string, action func()) ButtonView {
	return ButtonView{
		title:  title,
		action: action,
	}
}

func (b ButtonView) Padding(value int) ButtonView {
	b.style.Padding = value
	return b
}

func (b ButtonView) FontSize(size int) ButtonView {
	b.style.FontSize = size
	return b
}

func (b ButtonView) Node() Node {
	return Node{
		Type:    "Button",
		Text:    b.title,
		Style:   b.style,
		OnClick: b.action,
	}
}
