package main

import (
	tw "github.com/tinywidget/tinywidget"

	"tinyutils/run"
	"tinyutils/solitaire/ui"
)

func main() { run.Main("Solitaire", func() tw.Widget { return ui.New() }) }
