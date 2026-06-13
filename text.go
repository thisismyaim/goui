package goui

type TextView struct {
	value string
	style Style
}

func Text(value string) TextView {
	return TextView{
		value: value,
	}
}

func (t TextView) FontSize(size int) TextView {
	t.style.FontSize = size
	return t
}

func (t TextView) Bold() TextView {
	t.style.Bold = true
	return t
}

func (t TextView) Padding(value int) TextView {
	t.style.Padding = value
	return t
}

func (t TextView) Node() Node {
	return Node{
		Type:  "Text",
		Text:  t.value,
		Style: t.style,
	}
}
