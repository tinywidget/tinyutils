package main

import (
	tw "github.com/tinywidget/tinywidget"

	"tinyutils/notes/ui"
	"tinyutils/run"
)

func main() { run.Main("Notes", func() tw.Widget { return ui.New() }) }
