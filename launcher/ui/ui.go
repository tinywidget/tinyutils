// Package ui is the launcher: a home page with a tile for each app. It opens
// an app's page above itself. Everything in it is still there the next time,
// because the launcher keeps the page or the app has saved it.
package ui

import (
	"time"

	tw "github.com/tinywidget/tinywidget"

	"tinyutils/beep"
	"tinyutils/keep"
	"tinyutils/look"
)

// entry is an app that can be opened.
type entry struct {
	name string
	icon func(p *look.Pen)       // on 32 x 32
	make func(h *Home) tw.Widget // called when it is first opened
	life life
}

// life is how long an app's page is kept in memory. There isn't enough of it on
// the Guition board to keep all of them.
type life uint8

const (
	// stays is for an app that would lose something. Its page is kept from when
	// it is first opened, or if it is an idler, while it isn't idle.
	stays life = iota
	// saved is for an app that keeps everything with package keep. Its page is
	// dropped when it is closed, and made again the next time.
	saved
	// early is for an app that has something to do before it is opened. Its page
	// is made at the start, has to be a starter, and stays.
	early
)

// starter is an app that does something while its page isn't open.
type starter interface{ Start(app *tw.App) }

// idler is an app that loses nothing without its page at some times.
type idler interface{ Idle() bool }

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

	beep    sound
	beeping int // how many apps want it
}

// New builds the launcher.
func New() *Home { return build(apps) }

func build(apps []entry) *Home {
	h := &Home{beep: &beep.Beeper{}}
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

// Mount runs at the start.
func (h *Home) Mount() {
	for _, t := range h.tiles {
		if t.life == early {
			t.open().(starter).Start(h.App())
			h.frames.Start(h.App())
		}
	}
}

// open returns the app's page, and makes it if there is none yet.
func (t *tile) open() tw.Widget {
	if t.page == nil {
		t.page = &slot{home: t.home, tile: t, child: t.make(t.home)}
	}
	return t.page.child
}

// done reports whether the page of an app that isn't open can go.
func (t *tile) done() bool {
	if t.life == stays {
		i, ok := t.page.child.(idler)
		return ok && i.Idle()
	}
	return t.life == saved
}

// show opens an app.
func (h *Home) show(t *tile) {
	t.open()
	h.App().Push(t.page)
	h.frames.Start(h.App())
}

// tick keeps the lines on the tiles up to date. It goes on while an app is
// open, or while one has something to tell.
func (h *Home) tick(time.Time) bool {
	again := h.open != nil
	for _, t := range h.tiles {
		if t == h.open || t.page == nil {
			continue
		}
		if t.done() {
			keep.Flush() // what the page wanted to save soon
			t.page = nil
			free()
		} else if _, ok := t.page.child.(idler); ok {
			again = true // until it is idle
		}
	}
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
