package ui

import (
	"time"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"

	"tinyutils/game2048/board"
	"tinyutils/look"
)

const (
	gap    = 10 // between tiles
	corner = 12

	slideTime = 120 * time.Millisecond
	growTime  = 100 * time.Millisecond // of a new tile, after that
)

type phase uint8

const (
	still phase = iota
	sliding
	growing
)

// field shows the tiles and moves them. It paints nothing itself, so a new
// layout of it repaints only the tiles that moved.
type field struct {
	tw.Node
	places places
	tiles  [16]tile
	done   func() // the tiles are where they belong

	// The move that is being shown.
	phase  phase
	began  time.Time
	far    float32 // how much of the way is done, from 0 to 1
	slide  board.Slide
	next   board.Cells // after it
	added  int         // the cell of the new tile
	frames look.Frames
}

func (f *field) ChildCount() int { return 1 + len(f.tiles) }

func (f *field) ChildAt(i int) tw.Widget {
	if i == 0 {
		return &f.places
	}
	return &f.tiles[i-1]
}

// show puts tiles down at once.
func (f *field) show(cells board.Cells) {
	f.phase = still
	for i := range f.tiles {
		w := &f.tiles[i]
		if w.power != cells[i] || w.more != 0 {
			w.power, w.more = cells[i], 0
			w.MarkPaint()
		}
	}
	f.MarkLayout()
}

// move shows a move that ends with cells, one of which is new. If the last one
// is still going on, that is over now, so that fast swipes aren't held up.
func (f *field) move(s board.Slide, cells board.Cells, added int, now time.Time) {
	if f.phase == sliding {
		f.show(f.next)
	}
	f.grow(1)
	f.slide, f.next, f.added = s, cells, added
	f.phase, f.began, f.far = sliding, now, 0
	if f.frames.Each == nil {
		f.frames.Each = f.tick
	}
	f.frames.Start(f.App())
}

// tick runs in every frame of a move.
func (f *field) tick(now time.Time) bool {
	if f.App() == nil { // the page was closed meanwhile
		if f.phase != still {
			f.show(f.next)
			f.done()
		}
		return false
	}
	gone := now.Sub(f.began)
	switch f.phase {
	case sliding:
		if gone < slideTime {
			left := 1 - float32(gone)/float32(slideTime)
			f.far = 1 - left*left // it slows down
			f.MarkLayout()
			return true
		}
		f.show(f.next)
		f.phase, f.began = growing, now
		f.grow(0)
		f.done()
		return true
	case growing:
		far := min(float32(gone)/float32(growTime), 1)
		f.grow(far)
		if far < 1 {
			return true
		}
		f.phase = still
	}
	return false
}

// grow lets the new tile become as big as the others, and merged ones pop.
func (f *field) grow(far float32) {
	if f.phase != growing {
		return
	}
	pop := int(float32(f.Theme().Px(gap)/2) * min(2*far, 2-2*far))
	for i := range f.tiles {
		w, more := &f.tiles[i], 0
		switch {
		case i == f.added:
			more = -int((1 - far) * 0.35 * float32(w.Size().W))
		case f.slide.Merged[i]:
			more = pop
		}
		if more != w.more {
			w.more = more
			w.MarkPaint()
		}
	}
}

func (f *field) Layout(c tw.Constraints) tw.Size {
	margin := f.Theme().Px(gap) / 2
	cell := (min(c.MaxW, c.MaxH) - 2*margin) / 4
	side := 4*cell + 2*margin
	left, top := (c.MaxW-side)/2, (c.MaxH-side)/2
	tw.LayoutChild(&f.places, tw.Tight(side, side))
	tw.PlaceChild(&f.places, left, top)
	for i := range f.tiles {
		w := &f.tiles[i]
		x, y := i%4*cell, i/4*cell
		if w.power == 0 {
			tw.LayoutChild(w, tw.Tight(0, 0))
		} else {
			tw.LayoutChild(w, tw.Tight(cell, cell))
			if f.phase == sliding {
				to := int(f.slide.To[i])
				x += int(float32(to%4*cell-x) * f.far)
				y += int(float32(to/4*cell-y) * f.far)
			}
		}
		tw.PlaceChild(w, left+margin+x, top+margin+y)
	}
	return tw.Size{W: c.MaxW, H: c.MaxH}
}

// places are the empty ones behind the tiles.
type places struct{ tw.Node }

func (p *places) Layout(c tw.Constraints) tw.Size { return tw.Size{W: c.MaxW, H: c.MaxH} }

func (p *places) Paint(c *paint.Canvas) {
	t, s := p.Theme(), p.Size()
	margin := t.Px(gap) / 2
	cell := (s.W - 2*margin) / 4
	c.RRect(paint.XYWH(0, 0, s.W, s.H), t.Px(corner)+margin, t.Colors.SurfaceContainer)
	for i := range 16 {
		c.RRect(paint.XYWH(margin+i%4*cell+margin, margin+i/4*cell+margin, cell-2*margin, cell-2*margin),
			t.Px(corner), t.Colors.OutlineVariant)
	}
}
