package main

import (
	"log"
	"strconv"

	"gioui.org/app"
	"gioui.org/unit"

	"github.com/thisismyaim/goui"
)

func main() {
	go func() {
		window := new(app.Window)
		window.Option(
			app.Title("Goui Gio Counter"),
			app.Size(unit.Dp(420), unit.Dp(260)),
		)

		if err := run(window); err != nil {
			log.Fatal(err)
		}
	}()

	app.Main()
}

func run(window *app.Window) error {
	count := goui.State(0)

	renderer := goui.NewGioRenderer()

	gouiApp := goui.NewApp("Counter", func() goui.View {
		return CounterView(count)
	}, renderer)

	count.BindApp(gouiApp)

	for {
		e := window.Event()

		switch e := e.(type) {
		case app.DestroyEvent:
			return e.Err

		case app.FrameEvent:
			tree := gouiApp.Build()
			renderer.DrawFrame(e, tree)
		}
	}
}

func CounterView(count *goui.StateValue[int]) goui.View {
	return goui.VStack(
		goui.Text("Counter App").
			FontSize(30).
			Bold(),

		goui.Text("Count: "+strconv.Itoa(count.Get())),

		goui.HStack(
			goui.Button("-", func() {
				count.Set(count.Get() - 1)
			}),

			goui.Button("+", func() {
				count.Set(count.Get() + 1)
			}),
		).Spacing(10),
	).Padding(20).Spacing(12)
}
