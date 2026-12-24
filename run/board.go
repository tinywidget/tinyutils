//go:build tinygo

package run

import (
	"time"

	tw "github.com/tinywidget/tinywidget"
)

// board is a screen that can be touched.
type board interface {
	tw.Display
	tw.Pointer
}

// Main shows the page that new makes on the board. It never returns.
func Main(title string, new func() tw.Widget) {
	load()
	show(title, new)
}

func show(title string, new func() tw.Widget) {
	err := loop(new)
	for { // only after an error
		println(title, "stopped:", err.Error())
		time.Sleep(time.Second)
	}
}

// loop is App.Run with a ticker. A goroutine for that would need a stack.
func loop(new func() tw.Widget) error {
	b, err := open()
	if err != nil {
		return err
	}
	page := new()
	diagPage = page
	app := tw.NewApp(b, b, page)
	prepare(app)
	var t ticker
	for {
		drawn, err := app.Step()
		if err != nil {
			return err
		}
		t.tick(time.Now())
		if !drawn {
			time.Sleep(5 * time.Millisecond) // nothing to do: just watch for touch
		}
	}
}
