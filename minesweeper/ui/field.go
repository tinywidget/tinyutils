package ui

import (
	"time"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"

	"tinyutils/look"
	"tinyutils/minesweeper/mines"
)

const (
	cellSize = 58 // at least, for a finger: about 7 mm
	// The biggest field. All its cells exist from the start, and smaller
	// fields leave some out.
	maxColumns, maxRows = 8, 10

	holdTime = 400 * time.Millisecond // a longer touch flags a cell
)

// field shows a game. Each cell is a small widget of its own, because the
// toolkit repaints whole widgets. The touch handling is all here.
type field struct {
	tw.Node
	game          *mines.Game
	columns, rows int // there is room for
	cells         [maxColumns * maxRows]cell

	onTap, onHold func(i int)
	onRoom        func() // columns and rows changed, so it needs another game

	down  int // the cell the finger is on, plus 1
	since time.Time
}

func (f *field) ChildCount() int         { return len(f.cells) }
func (f *field) ChildAt(i int) tw.Widget { return &f.cells[i] }

// show starts another game.
func (f *field) show(g *mines.Game) {
	f.game, f.down = g, 0
	f.MarkLayout()
}

func (f *field) Layout(c tw.Constraints) tw.Size {
	s, least := tw.Size{W: c.MaxW, H: c.MaxH}, f.Theme().Px(cellSize)
	columns, rows := min(s.W/least, maxColumns), min(s.H/least, maxRows)
	if columns != f.columns || rows != f.rows {
		f.columns, f.rows = columns, rows
		f.onRoom()
	}
	columns, rows = f.game.Columns, f.game.Rows
	size := min(s.W/columns, s.H/rows)
	left, top := (s.W-columns*size)/2, (s.H-rows*size)/2
	for i := range len(f.cells) {
		w := &f.cells[i]
		if i < columns*rows {
			tw.LayoutChild(w, tw.Tight(size, size))
			tw.PlaceChild(w, left+i%columns*size, top+i/columns*size)
		} else {
			tw.LayoutChild(w, tw.Tight(0, 0))
		}
	}
	return s
}

// refresh repaints the cells that look different now.
func (f *field) refresh() {
	for i := range f.game.Cells {
		if to := f.face(i); to != f.cells[i].face {
			f.cells[i].face = to
			f.cells[i].MarkPaint()
		}
	}
}

func (f *field) face(i int) face {
	c, lost := f.game.Cells[i], f.game.State == mines.Lost
	switch {
	case c.Open && c.Mine:
		return exploded
	case c.Open:
		return open + face(c.Near)
	case lost && c.Flag && !c.Mine:
		return wrongFlag
	case c.Flag:
		return flagged
	case lost && c.Mine:
		return mined
	case f.down == i+1 && !f.game.Over():
		return pressed
	}
	return closed
}

// at returns the cell at x, y, or -1.
func (f *field) at(x, y int) int {
	from := f.Bounds()
	p := paint.Point{X: from.X0 + x, Y: from.Y0 + y}
	for i := range f.game.Cells {
		if f.cells[i].Bounds().Contains(p) {
			return i
		}
	}
	return -1
}

// Pointer comes in every frame while a finger is down, moving or not.
func (f *field) Pointer(e tw.PointerEvent) {
	at, now := f.at(e.X, e.Y), f.App().Clock()
	down := f.down - 1
	switch e.Kind {
	case tw.PointerDown:
		f.down, f.since = at+1, now
	case tw.PointerMove:
		if down < 0 {
			return
		}
		if at != down {
			f.down = 0 // slid away, so they don't want this one
		} else if now.Sub(f.since) >= holdTime && !f.game.Cells[at].Open {
			f.down = 0
			f.onHold(at)
			return
		}
	case tw.PointerUp:
		f.down = 0
		if down >= 0 && at == down {
			f.onTap(at)
			return
		}
	default:
		f.down = 0
	}
	f.refresh()
}

// face is what a cell looks like.
type face uint8

const (
	closed face = iota
	pressed
	flagged
	wrongFlag
	mined
	exploded
	open // plus the number of mines around it
)

type cell struct {
	tw.Node
	face face
}

func (c *cell) Layout(l tw.Constraints) tw.Size { return tw.Size{W: l.MaxW, H: l.MaxH} }

func (c *cell) Paint(to *paint.Canvas) {
	t, s := c.Theme(), c.Size()
	col := &t.Colors
	back := col.KeySpecial
	switch {
	case c.face == exploded:
		back = red
	case c.face == pressed || c.face >= open:
		back = col.Key
	}
	gap := t.Px(2)
	to.RRect(paint.Rect{X0: gap, Y0: gap, X1: s.W - gap, Y1: s.H - gap}, t.Px(10), back)

	switch c.face {
	case closed, pressed, open:
	case flagged, wrongFlag:
		c.icon(to, poleIcon, col.OnSurface)
		c.icon(to, clothIcon, red)
		if c.face == wrongFlag {
			c.icon(to, crossIcon, col.OnSurface)
		}
	case mined:
		c.icon(to, mineIcon, col.OnSurface)
	case exploded:
		c.icon(to, mineIcon, paint.Hex(0xFFFFFF))
	default:
		n := int(c.face - open)
		tints := &lightNumbers
		if look.IsDark(t) {
			tints = &darkNumbers
		}
		f, label := t.Fonts[tw.TitleLarge], "12345678"[n-1:n]
		to.Text(f, (s.W-f.Width(label))/2, (s.H-f.Height())/2, label, tints[n-1])
	}
}

func (c *cell) icon(to *paint.Canvas, i *paint.Icon, tint paint.Color) {
	i = c.Theme().Icon(i)
	to.Icon(i, (c.Size().W-i.Size)/2, (c.Size().H-i.Size)/2, tint)
}

var (
	red          = paint.Hex(0xE03131)
	lightNumbers = colours(0x1971C2, 0x2B8A3E, 0xE03131, 0x6741D9, 0xA61E4D, 0x0C8599, 0x212529, 0x868E96)
	darkNumbers  = colours(0x74C0FC, 0x8CE99A, 0xFF8787, 0xB197FC, 0xF783AC, 0x66D9E8, 0xF1F3F5, 0xADB5BD)
)

func colours(rgb ...uint32) (c [8]paint.Color) {
	for i := range c {
		c[i] = paint.Hex(rgb[i])
	}
	return
}
