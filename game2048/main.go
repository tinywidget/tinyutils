package main

import (
	tw "github.com/tinywidget/tinywidget"

	"tinyutils/game2048/ui"
	"tinyutils/run"
)

func main() { run.Main("2048", func() tw.Widget { return ui.New() }) }
