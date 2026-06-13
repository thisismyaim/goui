package main

import "github.com/thisismyaim/goui"

func main() {
	app := goui.VStack(
		goui.Text("Hello Goui").FontSize(30).Bold(),
		goui.Text("SwiftUI-inspired GUI in Go"),
		goui.Button("Save", func() {}),
	).Padding(20).Spacing(12)

	goui.Print(app)
}
