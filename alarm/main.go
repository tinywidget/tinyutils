package main

import (
	tw "github.com/tinywidget/tinywidget"

	"tinyutils/alarm/ui"
	"tinyutils/beep"
	"tinyutils/run"
)

func main() { run.Online("Alarm clock", func() tw.Widget { return ui.New(&beep.Beeper{}) }) }
