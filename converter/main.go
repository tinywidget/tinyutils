package main

import (
	tw "github.com/tinywidget/tinywidget"

	"tinyutils/converter/ui"
	"tinyutils/run"
)

func main() { run.Main("Converter", func() tw.Widget { return ui.New() }) }
