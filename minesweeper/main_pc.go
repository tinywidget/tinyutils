//go:build !tinygo

package main

import (
	"log"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/backend/desktop"

	"tinyutils/look"
	"tinyutils/minesweeper/ui"
)

func main() {
	win := desktop.Open("Minesweeper", 480, 800)
	app := tw.NewApp(win, win, ui.New())
	app.SetTheme(&look.Light)
	if err := win.Run(app); err != nil {
		log.Fatal(err)
	}
}
