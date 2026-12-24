package ui

import (
	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"
	"github.com/tinywidget/tinywidget/paint/icons"

	"tinyutils/converter/units"
)

// side is a unit and the number in it. A tap is for another unit.
type side struct {
	tw.Node
	unit    *units.Unit
	amount  amount
	pressed bool
	onTap   func()
}

func (s *side) ChildCount() int       { return 1 }
func (s *side) ChildAt(int) tw.Widget { return &s.amount }

func (s *side) set(unit *units.Unit, number string, failed bool) {
	if s.unit != unit {
		s.unit = unit
		s.MarkPaint()
	}
	if a := &s.amount; a.number != number {
		a.number, a.failed = number, failed
		a.MarkPaint()
	}
}

func (s *side) Layout(c tw.Constraints) tw.Size {
	t := s.Theme()
	size := tw.Size{W: c.MaxW, H: t.Px(112)}
	top, left := t.Px(12)+t.Fonts[tw.LabelLarge].Height(), t.Px(16)
	tw.LayoutChild(&s.amount, tw.Tight(size.W-2*left, size.H-top-t.Px(8)))
	tw.PlaceChild(&s.amount, left, top)
	return size
}

func (s *side) Pointer(e tw.PointerEvent) {
	if tapped(&s.Node, e, &s.pressed) {
		s.onTap()
	}
}

func (s *side) Paint(c *paint.Canvas) {
	t, w, h := s.Theme(), s.Size().W, s.Size().H
	col := &t.Colors
	back := col.SurfaceContainer
	if s.pressed {
		back = col.SurfacePressed
	}
	c.RRect(paint.XYWH(0, 0, w, h), t.Px(20), back)

	left, right, y := t.Px(16), w-t.Px(16), t.Px(10)
	f, icon := t.Fonts[tw.LabelLarge], t.Icon(icons.ExpandMore)
	x := c.Text(f, left, y, s.unit.Name, col.Primary)
	c.Icon(icon, x+t.Px(2), y+(f.Height()-icon.Size)/2, col.Primary)
	if x += icon.Size + t.Px(8); x+f.Width(s.unit.Symbol) <= right {
		c.Text(f, right-f.Width(s.unit.Symbol), y, s.unit.Symbol, col.OnSurfaceVariant)
	}
}

// amount is the number. It is a widget of its own, so that a key repaints only
// that.
type amount struct {
	tw.Node
	number string
	failed bool // number is a message
}

func (a *amount) Layout(c tw.Constraints) tw.Size { return tw.Size{W: c.MaxW, H: c.MaxH} }

func (a *amount) Paint(c *paint.Canvas) {
	t, s := a.Theme(), a.Size()
	f, front := numberFont(t, a.number, s.W), t.Colors.OnSurface
	if a.failed {
		f, front = t.Fonts[tw.LabelLarge], t.Colors.Error
	}
	c.Text(f, s.W-f.Width(a.number), (s.H-f.Height())/2, a.number, front)
}

// numberFont returns the biggest font in which s is at most width wide.
func numberFont(t *tw.Theme, s string, width int) *paint.Font {
	if t.Scale >= 1 && font44.Width(s) <= width {
		return font44
	}
	if font34.Width(s) <= width {
		return font34
	}
	return font26
}

// categoryButton shows the category, and is for another one.
type categoryButton struct {
	tw.Node
	name    string
	pressed bool
	onTap   func()
}

func (b *categoryButton) set(name string) {
	if b.name != name {
		b.name = name
		b.MarkPaint()
	}
}

func (b *categoryButton) Layout(c tw.Constraints) tw.Size {
	return tw.Size{W: c.MaxW, H: b.Theme().ButtonHeight}
}

func (b *categoryButton) Pointer(e tw.PointerEvent) {
	if tapped(&b.Node, e, &b.pressed) {
		b.onTap()
	}
}

func (b *categoryButton) Paint(c *paint.Canvas) {
	t, s := b.Theme(), b.Size()
	if b.pressed {
		c.RRect(paint.XYWH(0, 0, s.W, s.H), s.H/2, t.Colors.SurfacePressed)
	}
	f, icon := t.Fonts[tw.TitleLarge], t.Icon(icons.ExpandMore)
	x := c.Text(f, t.Px(16), (s.H-f.Height())/2, b.name, t.Colors.OnSurface)
	c.Icon(icon, x+t.Px(6), (s.H-icon.Size)/2, t.Colors.OnSurface)
}
