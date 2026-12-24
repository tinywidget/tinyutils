package main

import (
	tw "github.com/tinywidget/tinywidget"

	"tinyutils/launcher/ui"
	"tinyutils/run"
)

func main() { run.Online("Utilities", func() tw.Widget { return ui.New() }) }
