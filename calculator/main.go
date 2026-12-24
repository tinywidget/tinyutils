package main

import (
	tw "github.com/tinywidget/tinywidget"

	"tinyutils/calculator/ui"
	"tinyutils/run"
)

func main() { run.Main("Calculator", func() tw.Widget { return ui.New() }) }
