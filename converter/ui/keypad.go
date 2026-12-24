package ui

import (
	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"
	"github.com/tinywidget/tinywidget/paint/icons"

	"tinyutils/converter/units"
)

const (
	columns = 4
	rows    = 4
)

// keypad has all keys, and follows the finger for them, like the calculator's.
// The keys touch each other, so there are no gaps where a tap does nothing.
type keypad struct {
	tw.Node
	press func(units.Key)
	keys  [14]key
	down  *key // under the finger, or nil
	x, y  int  // where the finger was last
}

func newKeypad(press func(units.Key)) *keypad {
	p := &keypad{press: press}
	for i, r := range []rune("789456123±0.") {
		p.keys[i] = key{key: units.Key(r), label: string(r), col: i % 3, row: i / 3, high: 1}
	}
	p.keys[12] = key{key: units.Backspace, col: 3, row: 0, high: 2}
	p.keys[13] = key{key: units.Clear, label: "C", col: 3, row: 2, high: 2}
	return p
}

// allowSign turns the key for the sign on or off.
func (p *keypad) allowSign(on bool) {
	for i := range len(p.keys) {
		if k := &p.keys[i]; k.key == units.Sign && k.off == on {
			k.off = !on
			k.MarkPaint()
		}
	}
}

func (p *keypad) ChildCount() int         { return len(p.keys) }
func (p *keypad) ChildAt(i int) tw.Widget { return &p.keys[i] }

func (p *keypad) Layout(c tw.Constraints) tw.Size {
	s := tw.Size{W: c.MaxW, H: c.MaxH}
	for i := range len(p.keys) {
		k := &p.keys[i]
		x, y := s.W*k.col/columns, s.H*k.row/rows
		tw.LayoutChild(k, tw.Tight(s.W*(k.col+1)/columns-x, s.H*(k.row+k.high)/rows-y))
		tw.PlaceChild(k, x, y)
	}
	return s
}

// Pointer presses a key as soon as the finger lands, which feels faster than
// waiting for it to lift.
func (p *keypad) Pointer(e tw.PointerEvent) {
	switch e.Kind {
	case tw.PointerDown:
		p.land(e.X, e.Y)
	case tw.PointerMove:
		// When typing fast, the next finger lands before the last one lifts.
		// The touchscreen reports that as a jump.
		dx, dy, jump := e.X-p.x, e.Y-p.y, p.Theme().Px(48)
		if dx*dx+dy*dy > jump*jump {
			p.lift()
			p.land(e.X, e.Y)
		}
		p.x, p.y = e.X, e.Y
	default:
		p.lift()
	}
}

func (p *keypad) land(x, y int) {
	p.x, p.y = x, y
	at := paint.Point{X: x + p.Bounds().X0, Y: y + p.Bounds().Y0}
	for i := range len(p.keys) {
		if k := &p.keys[i]; k.Bounds().Contains(at) && !k.off {
			p.down, k.pressed = k, true
			k.MarkPaint()
			p.press(k.key)
			return
		}
	}
}

func (p *keypad) lift() {
	if p.down != nil {
		p.down.pressed = false
		p.down.MarkPaint()
		p.down = nil
	}
}

type key struct {
	tw.Node
	key            units.Key
	label          string // Backspace has an icon instead
	col, row, high int
	off, pressed   bool
}

func (k *key) Layout(c tw.Constraints) tw.Size { return tw.Size{W: c.MaxW, H: c.MaxH} }

func (k *key) Paint(c *paint.Canvas) {
	t, s := k.Theme(), k.Size()
	col := &t.Colors
	back, front := col.Key, col.OnSurface
	switch {
	case k.off:
		back, front = col.SurfaceContainer, col.OutlineVariant
	case k.key == units.Backspace, k.key == units.Clear, k.key == units.Sign:
		back = col.KeySpecial
	}
	if k.pressed {
		back = back.Mix(front, 8)
	}
	gap := t.Px(5)
	c.RRect(paint.Rect{X0: gap, Y0: gap, X1: s.W - gap, Y1: s.H - gap}, t.Px(28), back)
	if k.key == units.Backspace {
		icon := t.Icon(icons.Backspace)
		c.Icon(icon, (s.W-icon.Size)/2, (s.H-icon.Size)/2, front)
		return
	}
	f := font34
	if t.Scale < 1 {
		f = font26
	}
	c.Text(f, (s.W-f.Width(k.label))/2, (s.H-f.Height())/2, k.label, front)
}
