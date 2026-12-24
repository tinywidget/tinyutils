package ui

import (
	tw "github.com/tinywidget/tinywidget"

	alarm "tinyutils/alarm/ui"
	calculator "tinyutils/calculator/ui"
	converter "tinyutils/converter/ui"
	game2048 "tinyutils/game2048/ui"
	minesweeper "tinyutils/minesweeper/ui"
	notes "tinyutils/notes/ui"
	settings "tinyutils/settings/ui"
	solitaire "tinyutils/solitaire/ui"
	sudoku "tinyutils/sudoku/ui"
	timer "tinyutils/timer/ui"
)

// apps are the tiles, in order. This is all that the launcher has to know
// about an app. If its page has them, it also uses the methods of pauser,
// teller and look.Typist.
var apps = []entry{
	{"Calculator", calculator.Icon, func(*Home) tw.Widget { return calculator.New() }, stays},
	{"Timer", timer.Icon, func(h *Home) tw.Widget { return timer.New(h.cover(), h.beeper()) }, stays},
	{"Alarm clock", alarm.Icon, func(h *Home) tw.Widget { return alarm.New(h.cover(), h.beeper()) }, early},
	{"Notes", notes.Icon, func(*Home) tw.Widget { return notes.New() }, saved},
	{"Converter", converter.Icon, func(*Home) tw.Widget { return converter.New() }, saved},
	{"Minesweeper", minesweeper.Icon, func(*Home) tw.Widget { return minesweeper.New() }, saved},
	{"2048", game2048.Icon, func(*Home) tw.Widget { return game2048.New() }, saved},
	{"Sudoku", sudoku.Icon, func(*Home) tw.Widget { return sudoku.New() }, saved},
	{"Solitaire", solitaire.Icon, func(*Home) tw.Widget { return solitaire.New() }, saved},
	{"Settings", settings.Icon, func(*Home) tw.Widget { return settings.New() }, saved},
}
