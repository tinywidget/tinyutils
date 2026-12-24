package main

import (
	tw "github.com/tinywidget/tinywidget"

	"tinyutils/minesweeper/ui"
	"tinyutils/run"
)

func main() { run.Main("Minesweeper", func() tw.Widget { return ui.New() }) }
