package ui

import (
	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"
	"github.com/tinywidget/tinywidget/paint/icons"

	"tinyutils/calculator/calc"
)

const (
	columns = 4
	rows    = 5
)

// keypad has all keys, and follows the finger for them. The keys touch each
// other, so there are no gaps where a tap does nothing.
type keypad struct {
	tw.Node
	press func(calc.Key)
	keys  [rows * columns]key
	down  *key // under the finger, or nil
	x, y  int  // where the finger was last
}

func newKeypad(press func(calc.Key)) *keypad {
	p := &keypad{press: press}
	labels := [...]string{
		"C", "", "%", "÷",
		"7", "8", "9", "×",
		"4", "5", "6", "–",
		"1", "2", "3", "+",
		"±", "0", ".", "=",
	}
	for i, k := range []calc.Key{
		calc.Clear, calc.Backspace, calc.Percent, calc.Divide,
		'7', '8', '9', calc.Times,
		'4', '5', '6', calc.Minus,
		'1', '2', '3', calc.Plus,
		calc.Sign, '0', calc.Point, calc.Equals,
	} {
		p.keys[i].key, p.keys[i].label = k, labels[i]
	}
	return p
}

func (p *keypad) ChildCount() int         { return len(p.keys) }
func (p *keypad) ChildAt(i int) tw.Widget { return &p.keys[i] }

func (p *keypad) Layout(c tw.Constraints) tw.Size {
	s := tw.Size{W: c.MaxW, H: c.MaxH}
	for i := range len(p.keys) {
		col, row := i%columns, i/columns
		x, y := s.W*col/columns, s.H*row/rows
		tw.LayoutChild(&p.keys[i], tw.Tight(s.W*(col+1)/columns-x, s.H*(row+1)/rows-y))
		tw.PlaceChild(&p.keys[i], x, y)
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
	s := p.Size()
	if x < 0 || y < 0 || x >= s.W || y >= s.H {
		return
	}
	p.down = &p.keys[y*rows/s.H*columns+x*columns/s.W]
	p.down.pressed = true
	p.down.MarkPaint()
	p.press(p.down.key)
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
	key     calc.Key
	label   string // Backspace has an icon instead
	pressed bool
}

func (k *key) Layout(c tw.Constraints) tw.Size { return tw.Size{W: c.MaxW, H: c.MaxH} }

func (k *key) colours() (back, front paint.Color) {
	c := &k.Theme().Colors
	switch k.key {
	case calc.Equals:
		return c.Primary, c.OnPrimary
	case calc.Plus, calc.Minus, calc.Times, calc.Divide:
		return c.Surface.Mix(c.Primary, 7), c.Primary
	case calc.Clear, calc.Backspace, calc.Percent:
		return c.KeySpecial, c.OnSurface
	}
	return c.Key, c.OnSurface
}

func (k *key) Paint(c *paint.Canvas) {
	t, s := k.Theme(), k.Size()
	back, front := k.colours()
	if k.pressed {
		back = back.Mix(front, 8)
	}
	gap := t.Px(5)
	c.RRect(paint.Rect{X0: gap, Y0: gap, X1: s.W - gap, Y1: s.H - gap}, t.Px(28), back)
	if k.key == calc.Backspace {
		icon := t.Icon(icons.Backspace)
		c.Icon(icon, (s.W-icon.Size)/2, (s.H-icon.Size)/2, front)
		return
	}
	f := font40
	if t.Scale < 1 {
		f = font30
	}
	c.Text(f, (s.W-f.Width(k.label))/2, (s.H-f.Height())/2, k.label, front)
}
