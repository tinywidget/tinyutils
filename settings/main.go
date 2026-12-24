package main

import (
	tw "github.com/tinywidget/tinywidget"

	"tinyutils/run"
	"tinyutils/settings/ui"
)

func main() { run.Online("Settings", func() tw.Widget { return ui.New() }) }
