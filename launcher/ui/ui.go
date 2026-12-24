// Package ui is the launcher: a home page with a tile for each app. It opens
// an app's page above itself, and keeps it when that is closed, so everything
// in it is still there the next time.
package ui

import (
	"time"

	tw "github.com/tinywidget/tinywidget"

	"tinyutils/look"
)

// entry is an app that can be opened.
type entry struct {
	name string
	icon func(p *look.Pen)       // on 32 x 32
	make func(h *Home) tw.Widget // called when it is first opened
}

// pauser is an app that has something to stop while an alarm covers it.
// Opening and closing its page doesn't need this: it can have the methods
// Mount and Unmount.
type pauser interface {
	Pause()
	Resume()
}

// teller is an app that has a line for its tile, about what is going on. It
// adds that to to, or nothing.
type teller interface{ Status(to []byte) []byte }

// Home is the whole program.
type Home struct {
	tw.Scaffold
	tiles  []*tile
	open   *tile // the app on the screen, or nil
	frames look.Frames
}

// New builds the launcher.
func New() *Home { return build(apps) }

func build(apps []entry) *Home {
	h := &Home{}
	h.frames.Each = h.tick
	grid := &grid{}
	for i := range apps {
		t := &tile{entry: &apps[i], home: h}
		h.tiles = append(h.tiles, t)
		grid.children = append(grid.children, t)
	}
	h.AppBar = &tw.AppBar{Title: "Utilities", Actions: []tw.Widget{&look.ThemeButton{}}}
	h.Body = &tw.SingleChildScrollView{Child: grid}
	return h
}

// show opens an app.
func (h *Home) show(t *tile) {
	if t.page == nil {
		t.page = &slot{home: h, tile: t, child: t.make(h)}
	}
	h.App().Push(t.page)
	h.frames.Start(h.App())
}

// tick keeps the lines on the tiles up to date. It goes on while an app is
// open, or while one has something to tell.
func (h *Home) tick(time.Time) bool {
	again := h.open != nil
	for _, t := range h.tiles {
		again = t.status.update(t) || again
	}
	return again
}

// Type passes a PC's keyboard on to the open app.
func (h *Home) Type(r rune) {
	if h.open != nil {
		if t, ok := h.open.page.child.(look.Typist); ok {
			t.Type(r)
		}
	}
}

// slot is the page of an app. It tells the launcher when it opens and closes.
type slot struct {
	tw.Node
	home  *Home
	tile  *tile
	child tw.Widget
}

func (s *slot) Mount()                { s.home.open = s.tile }
func (s *slot) Unmount()              { s.home.open = nil }
func (s *slot) ChildCount() int       { return 1 }
func (s *slot) ChildAt(int) tw.Widget { return s.child }
func (s *slot) Layout(c tw.Constraints) tw.Size {
	tw.PlaceChild(s.child, 0, 0)
	return tw.LayoutChild(s.child, c)
}

// cover pauses the open app while the timer's alarm is above it. It is one of
// the timer's signals.
func (h *Home) cover() cover { return cover{h} }

type cover struct{ home *Home }

func (c cover) Start() {
	if p := c.home.pauser(); p != nil {
		p.Pause()
	}
}

func (c cover) Stop() {
	if p := c.home.pauser(); p != nil {
		p.Resume()
	}
}

func (h *Home) pauser() pauser {
	if h.open == nil {
		return nil
	}
	p, _ := h.open.page.child.(pauser)
	return p
}
