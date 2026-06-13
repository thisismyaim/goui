package goui

import (
	"image/color"

	"gioui.org/app"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// GioRenderer renders Goui nodes into a Gio window.
//
// For now this is a simple visual renderer.
// Next phase will connect real mouse clicks.
type GioRenderer struct {
	ops   op.Ops
	theme *material.Theme
}

// NewGioRenderer creates a Gio renderer.
func NewGioRenderer() *GioRenderer {
	return &GioRenderer{
		theme: material.NewTheme(),
	}
}

// Render satisfies the Renderer interface.
//
// App.Render() calls this method. For PrintRenderer it prints.
// For GioRenderer we keep Render lightweight because Gio rendering happens
// inside DrawFrame.
func (r *GioRenderer) Render(node Node) {
	// Gio rendering is frame-based.
	// Actual drawing happens in DrawFrame.
}

// DrawFrame draws the current Goui node tree into a Gio frame.
func (r *GioRenderer) DrawFrame(e app.FrameEvent, node Node) {
	gtx := app.NewContext(&r.ops, e)

	r.drawNode(gtx, node)

	e.Frame(gtx.Ops)
}

func (r *GioRenderer) drawNode(gtx layout.Context, node Node) layout.Dimensions {
	switch node.Type {
	case "VStack":
		return r.drawVStack(gtx, node)

	case "HStack":
		return r.drawHStack(gtx, node)

	case "Text":
		return r.drawText(gtx, node)

	case "Button":
		return r.drawButton(gtx, node)

	default:
		return layout.Dimensions{}
	}
}

func (r *GioRenderer) drawVStack(gtx layout.Context, node Node) layout.Dimensions {
	children := make([]layout.FlexChild, 0, len(node.Children))

	for _, child := range node.Children {
		childNode := child

		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return r.drawNode(gtx, childNode)
		}))
	}

	inset := layout.UniformInset(unitDp(float32(node.Style.Padding)))

	return inset.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{
			Axis:      layout.Vertical,
			Spacing:   layout.SpaceStart,
			Alignment: layout.Start,
		}.Layout(gtx, children...)
	})
}

func (r *GioRenderer) drawHStack(gtx layout.Context, node Node) layout.Dimensions {
	children := make([]layout.FlexChild, 0, len(node.Children))

	for _, child := range node.Children {
		childNode := child

		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return r.drawNode(gtx, childNode)
		}))
	}

	inset := layout.UniformInset(unitDp(float32(node.Style.Padding)))

	return inset.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{
			Axis:      layout.Horizontal,
			Spacing:   layout.SpaceStart,
			Alignment: layout.Middle,
		}.Layout(gtx, children...)
	})
}

func (r *GioRenderer) drawText(gtx layout.Context, node Node) layout.Dimensions {
	size := 16
	if node.Style.FontSize > 0 {
		size = node.Style.FontSize
	}

	label := material.Label(r.theme, unitSp(float32(size)), node.Text)

	if node.Style.Bold {
		label.Font.Weight = font.Bold
	}

	label.Color = color.NRGBA{R: 20, G: 20, B: 20, A: 255}

	return label.Layout(gtx)
}

func (r *GioRenderer) drawButton(gtx layout.Context, node Node) layout.Dimensions {
	clickable := new(widget.Clickable)

	button := material.Button(r.theme, clickable, node.Text)

	return button.Layout(gtx)
}
