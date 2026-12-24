package ui

import (
	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"

	"tinyutils/look"
	"tinyutils/sudoku/puzzle"
)

// field shows a puzzle. Each cell is a small widget of its own, because the
// toolkit repaints whole widgets. The touch handling is all here.
type field struct {
	tw.Node
	game  *puzzle.Game
	at    int // the cell that was picked, or -1
	cells [81]cell

	size        int // of a cell
	thin, thick int // lines
	origin      paint.Point

	onPick func()
}

func (f *field) ChildCount() int         { return len(f.cells) }
func (f *field) ChildAt(i int) tw.Widget { return &f.cells[i] }

// place is where a row or column begins.
func (f *field) place(n int) int {
	return f.thick + n*(f.size+f.thin) + n/3*(f.thick-f.thin)
}

func (f *field) Layout(c tw.Constraints) tw.Size {
	t, side := f.Theme(), min(c.MaxW, c.MaxH)
	f.thin, f.thick = 1, t.Px(3)
	f.size = (side - 4*f.thick - 6*f.thin) / 9
	f.origin = paint.Point{X: (c.MaxW - f.side()) / 2}
	for i := range f.cells {
		w := &f.cells[i]
		tw.LayoutChild(w, tw.Tight(f.size, f.size))
		tw.PlaceChild(w, f.origin.X+f.place(i%9), f.place(i/9))
	}
	return tw.Size{W: c.MaxW, H: f.side()}
}

func (f *field) side() int { return f.place(9) }

// Paint draws the lines. The cells cover the rest.
func (f *field) Paint(c *paint.Canvas) {
	col, side := &f.Theme().Colors, f.side()
	c.Fill(paint.XYWH(f.origin.X, 0, side, side), col.OnSurfaceVariant)
	wide := 3*f.size + 2*f.thin
	for i := range 9 {
		c.Fill(paint.XYWH(f.origin.X+f.place(i%3*3), f.place(i/3*3), wide, wide), col.Outline.Mix(col.Key, 14))
	}
}

// Pointer picks the cell under the finger.
func (f *field) Pointer(e tw.PointerEvent) {
	if e.Kind != tw.PointerDown && e.Kind != tw.PointerMove {
		return
	}
	x, y := e.X-f.origin.X, e.Y
	if x < 0 || y < 0 || x >= f.side() || y >= f.side() {
		return
	}
	column, row := 8, 8
	for column > 0 && x < f.place(column) {
		column--
	}
	for row > 0 && y < f.place(row) {
		row--
	}
	f.pick(9*row + column)
}

func (f *field) pick(i int) {
	if i != f.at && !f.game.Solved() {
		f.at = i
		f.refresh()
		f.onPick()
	}
}

// refresh repaints the cells that look different now.
func (f *field) refresh() {
	wrong := f.game.Conflicts()
	digit := uint8(0) // that is picked
	if f.at >= 0 {
		digit = f.game.Cells[f.at].Digit
	}
	for i, c := range f.game.Cells {
		to := face{digit: c.Digit, given: c.Given, notes: c.Notes, wrong: wrong[i]}
		switch {
		case f.at < 0:
		case i == f.at:
			to.back = picked
		case digit > 0 && c.Digit == digit:
			to.back = same
		case puzzle.Sees(f.at, i):
			to.back = near
		}
		if w := &f.cells[i]; w.face != to {
			w.face = to
			w.MarkPaint()
		}
	}
}

type back uint8

const (
	plain back = iota
	near       // in the row, column or box of the picked cell
	same       // has its digit
	picked
)

// face is what a cell looks like.
type face struct {
	digit uint8
	given bool
	wrong bool
	back  back
	notes uint16
}

type cell struct {
	tw.Node
	face face
}

func (w *cell) Layout(c tw.Constraints) tw.Size { return tw.Size{W: c.MaxW, H: c.MaxH} }
func (w *cell) Opaque() bool                    { return true }

func (w *cell) Paint(c *paint.Canvas) {
	t, s := w.Theme(), w.Size()
	col, ink := &t.Colors, inkOf(t)
	back := col.Key
	switch w.face.back {
	case near:
		back = back.Mix(col.OnSurface, 3)
	case same:
		back = back.Mix(ink, 8)
	case picked:
		back = back.Mix(ink, 14)
	}
	c.Fill(paint.XYWH(0, 0, s.W, s.H), back)

	if d := w.face.digit; d > 0 {
		front := ink
		if w.face.given {
			front = col.OnSurface
		}
		if w.face.wrong {
			front = col.Error
			// The colour alone is hard to see for some.
			c.Fill(paint.XYWH(s.W/5, s.H-t.Px(6), s.W-2*(s.W/5), t.Px(3)), front)
		}
		f := t.Fonts[tw.TitleLarge]
		r := rune('0' + d)
		c.Rune(f, (s.W-f.RuneWidth(r))/2, (s.H-f.Height())/2, r, front)
		return
	}
	f := font17
	if t.Scale < 1 {
		f = font13
	}
	front := col.OnSurface.Mix(back, 6)
	for i := range 9 {
		if w.face.notes>>i&1 != 0 {
			r := rune('1' + i)
			x, y := (2*(i%3)+1)*s.W/6, (2*(i/3)+1)*s.H/6 // the middle of it
			c.Rune(f, x-f.RuneWidth(r)/2, y-f.Height()/2, r, front)
		}
	}
}

// Digits that aren't part of the puzzle look like ink. Orange, the theme's
// colour, would be too much like the red of a mistake.
var lightInk, darkInk = paint.Hex(0x1864AB), paint.Hex(0x74C0FC)

func inkOf(t *tw.Theme) paint.Color {
	if look.IsDark(t) {
		return darkInk
	}
	return lightInk
}
