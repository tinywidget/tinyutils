package main

import (
	tw "github.com/tinywidget/tinywidget"

	"tinyutils/run"
	"tinyutils/timer/ui"
)

func main() { run.Main("Timer", func() tw.Widget { return ui.New() }) }
