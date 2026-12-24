//go:build tinygo

package run

import (
	"time"

	tw "github.com/tinywidget/tinywidget"

	"tinyutils/look"
)

// board is a screen that can be touched.
type board interface {
	tw.Display
	tw.Pointer
}

// Main shows page on the board. It never returns.
func Main(title string, page tw.Widget) {
	b, err := open()
	if err == nil {
		app := tw.NewApp(b, b, page)
		app.SetTheme(&look.Light)
		err = app.Run()
	}
	for { // only after an error
		println(title, "stopped:", err.Error())
		time.Sleep(time.Second)
	}
}
