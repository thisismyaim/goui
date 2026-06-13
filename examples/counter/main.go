package main

import (
	"fmt"
	"strconv"

	"github.com/thisismyaim/goui"
)

func main() {
	count := goui.State(0)

	renderer := goui.NewPrintRenderer()

	app := goui.NewApp("Counter", func() goui.View {
		return CounterView(count)
	}, renderer)

	count.OnChange(func(value int) {
		fmt.Println()
		fmt.Println("State changed:", value)
		fmt.Println("State changed, re-rendering...")
		fmt.Println()
	})

	count.BindApp(app)

	app.Render()

	fmt.Println()
	app.ClickAt(160, 100)

	fmt.Println()
	app.ClickAt(160, 100)

	fmt.Println()
	app.ClickAt(30, 100)

	fmt.Println()
	app.ClickAt(10, 10)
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
