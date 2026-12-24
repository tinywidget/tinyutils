package ui

import (
	tw "github.com/tinywidget/tinywidget"

	calculator "tinyutils/calculator/ui"
	minesweeper "tinyutils/minesweeper/ui"
	timer "tinyutils/timer/ui"
)

// apps are the tiles, in order. This is all that the launcher has to know
// about an app. If its page has them, it also uses the methods of pauser,
// teller and look.Typist.
var apps = []entry{
	{"Calculator", calculator.Icon, func(*Home) tw.Widget { return calculator.New() }},
	{"Minesweeper", minesweeper.Icon, func(*Home) tw.Widget { return minesweeper.New() }},
	{"Timer", timer.Icon, func(h *Home) tw.Widget { return timer.New(h.cover()) }},
}
