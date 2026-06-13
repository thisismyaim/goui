package goui

// Rect describes where a view is placed on screen.
type Rect struct {
	X      int
	Y      int
	Width  int
	Height int
}

// Contains returns true if a point is inside the rectangle.
func (r Rect) Contains(x, y int) bool {
	return x >= r.X &&
		y >= r.Y &&
		x <= r.X+r.Width &&
		y <= r.Y+r.Height
}
