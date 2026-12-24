package ui

import (
	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"
	"github.com/tinywidget/tinywidget/paint/icons"
)

const (
	columns = 6
	rows    = 2
)

// What the keys that aren't digits do.
const (
	undo = 10 + iota
	erase
	notes
)

// pad has the keys, and follows the finger for them. They touch each other, so
// there are no gaps where a tap does nothing.
type pad struct {
	tw.Node
	press func(key int)
	keys  [rows * columns]key
	down  *key // under the finger, or nil
}

func newPad(press func(key int)) *pad {
	p := &pad{press: press}
	for i, k := range [...]int{1, 2, 3, 4, 5, undo, 6, 7, 8, 9, erase, notes} {
		p.keys[i].key = k
	}
	return p
}

// find returns the key for a digit or one of the others.
func (p *pad) find(k int) *key {
	for i := range p.keys {
		if p.keys[i].key == k {
			return &p.keys[i]
		}
	}
	return nil
}

func (p *pad) ChildCount() int         { return len(p.keys) }
func (p *pad) ChildAt(i int) tw.Widget { return &p.keys[i] }

func (p *pad) Layout(c tw.Constraints) tw.Size {
	s := tw.Size{W: c.MaxW, H: c.MaxH}
	for i := range p.keys {
		column, row := i%columns, i/columns
		x, y := s.W*column/columns, s.H*row/rows
		tw.LayoutChild(&p.keys[i], tw.Tight(s.W*(column+1)/columns-x, s.H*(row+1)/rows-y))
		tw.PlaceChild(&p.keys[i], x, y)
	}
	return s
}

// Pointer presses a key as soon as the finger lands, which feels faster than
// waiting for it to lift.
func (p *pad) Pointer(e tw.PointerEvent) {
	switch e.Kind {
	case tw.PointerDown:
		s := p.Size()
		if e.X < 0 || e.Y < 0 || e.X >= s.W || e.Y >= s.H {
			return
		}
		p.down = &p.keys[e.Y*rows/s.H*columns+e.X*columns/s.W]
		p.down.pressed = true
		p.down.MarkPaint()
		p.press(p.down.key)
	case tw.PointerUp, tw.PointerCancel:
		p.lift()
	}
}

func (p *pad) lift() {
	if p.down != nil {
		p.down.pressed = false
		p.down.MarkPaint()
		p.down = nil
	}
}

type key struct {
	tw.Node
	key     int
	left    int  // of a digit
	off     bool // does nothing now
	on      bool // for notes
	pressed bool
}

// show changes what the key looks like.
func (k *key) show(left int, off, on bool) {
	if k.left != left || k.off != off || k.on != on {
		k.left, k.off, k.on = left, off, on
		k.MarkPaint()
	}
}

func (k *key) Layout(c tw.Constraints) tw.Size { return tw.Size{W: c.MaxW, H: c.MaxH} }

func (k *key) Paint(c *paint.Canvas) {
	t, s := k.Theme(), k.Size()
	col := &t.Colors
	back, front, small := col.Key, col.OnSurface, col.OnSurfaceVariant
	if k.key > 9 {
		back = col.KeySpecial
		small = front
	}
	switch {
	case k.on:
		back, front, small = col.Primary, col.OnPrimary, col.OnPrimary
	case k.off:
		front = back.Mix(front, 10)
		small = front
	}
	if k.pressed {
		back = back.Mix(front, 8)
	}
	gap := t.Px(4)
	c.RRect(paint.Rect{X0: gap, Y0: gap, X1: s.W - gap, Y1: s.H - gap}, t.Px(18), back)

	// A digit or an icon, and a small line below it.
	f, line := t.Fonts[tw.TitleLarge], t.Fonts[tw.BodySmall]
	top := (s.H - f.Height() - line.Height()) / 2
	below := top + f.Height()
	if k.key <= 9 {
		r := rune('0' + k.key)
		c.Rune(f, (s.W-f.RuneWidth(r))/2, top, r, front)
		r = rune('0' + k.left)
		c.Rune(line, (s.W-line.RuneWidth(r))/2, below, r, small)
		return
	}
	icon, label := undoIcon, "Undo"
	switch k.key {
	case erase:
		icon, label = icons.Backspace, "Erase"
	case notes:
		icon, label = pencilIcon, "Notes"
	}
	icon = t.Icon(icon)
	c.Icon(icon, (s.W-icon.Size)/2, top+(f.Height()-icon.Size)/2, front)
	c.Text(line, (s.W-line.Width(label))/2, below, label, small)
}
