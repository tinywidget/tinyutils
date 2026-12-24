// Package run shows an app on whatever it was built for: a window on a PC, or
// the screen of one of the boards. Each board has a file here, which its
// chip's build tag picks.
//
// It also does what goes on whichever page is open: it saves what has changed,
// and keeps Wi-Fi and the clock going.
package run

import (
	"time"

	tw "github.com/tinywidget/tinywidget"

	"tinyutils/keep"
	"tinyutils/look"
	"tinyutils/prefs"
	"tinyutils/wifi"
)

// load gets what was saved. It has to run before any page is made, because the
// apps load theirs in New. That is why Main takes a function.
func load() {
	diagStart()
	keep.Use(keep.Default())
	prefs.Load()
}

// prepare connects an app with what was loaded.
func prepare(app *tw.App) {
	if prefs.Now.Dark {
		app.SetTheme(&look.Dark)
	} else {
		app.SetTheme(&look.Light)
	}
	look.OnTheme = func(dark bool) {
		prefs.Now.Dark = dark
		prefs.Save()
	}
	keep.Failed = func(err error) { app.ShowSnackBar("Not saved: " + err.Error()) }
	wifi.Board.Post = app.Post
}

// ticker does the regular work, between two frames.
type ticker struct{ next time.Time }

func (t *ticker) tick(now time.Time) {
	diagTick(now)
	keep.Tick(now)
	if now.Before(t.next) {
		return
	}
	t.next = now.Add(time.Second)
	if wifi.Board.Radio != nil {
		wifi.Board.Tick(now)
	}
}
