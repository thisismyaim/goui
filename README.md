# Goui

Goui is an experimental SwiftUI-inspired declarative GUI framework for Go.

The goal is to provide a clean Go-native API for building user interfaces:

```go
goui.VStack(
    goui.Text("Hello Goui").FontSize(30).Bold(),
    goui.Button("Save", func() {
        fmt.Println("Saved")
    }),
).Padding(20)
