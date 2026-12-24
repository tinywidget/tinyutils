package main

import (
	tw "github.com/tinywidget/tinywidget"

	"tinyutils/run"
	"tinyutils/sudoku/ui"
)

func main() { run.Main("Sudoku", func() tw.Widget { return ui.New() }) }
