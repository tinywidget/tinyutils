//go:build tinygo

package main

import (
	"time"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/backend/jc4880"

	"tinyutils/look"
	"tinyutils/minesweeper/ui"
)

func main() {
	board, err := jc4880.Open()
	if err == nil {
		app := tw.NewApp(board, board, ui.New())
		app.SetTheme(&look.Light)
		err = app.Run()
	}
	for { // only after an error
		println(err.Error())
		time.Sleep(time.Second)
	}
}
