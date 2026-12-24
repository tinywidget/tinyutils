package ui

import (
	"bytes"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"

	"tinyutils/look"
)

// grid puts the tiles in two columns.
type grid struct {
	tw.Node
	children []tw.Widget
}

func (g *grid) ChildCount() int         { return len(g.children) }
func (g *grid) ChildAt(i int) tw.Widget { return g.children[i] }

func (g *grid) Layout(c tw.Constraints) tw.Size {
	const columns = 2
	t := g.Theme()
	gap, high := t.Px(16), t.Px(216)
	wide := (c.MaxW - (columns+1)*gap) / columns
	for i, w := range g.children {
		tw.LayoutChild(w, tw.Tight(wide, high))
		tw.PlaceChild(w, gap+i%columns*(wide+gap), gap+i/columns*(high+gap))
	}
	rows := (len(g.children) + columns - 1) / columns
	return tw.Size{W: c.MaxW, H: gap + rows*(high+gap)}
}

// tile opens an app.
type tile struct {
	tw.Node
	*entry
	home    *Home
	page    *slot // nil until the app was opened once
	picture *paint.Icon
	status  status
	pressed bool
}

func (t *tile) ChildCount() int       { return 1 }
func (t *tile) ChildAt(int) tw.Widget { return &t.status }

func (t *tile) Layout(c tw.Constraints) tw.Size {
	th := t.Theme()
	if t.picture == nil {
		t.picture = look.IconOf(th.Px(64), t.icon)
	}
	line := th.Fonts[tw.BodySmall].Height()
	tw.LayoutChild(&t.status, tw.Tight(c.MaxW-2*th.Px(20), line))
	tw.PlaceChild(&t.status, th.Px(20), c.MaxH-th.Px(14)-line)
	return tw.Size{W: c.MaxW, H: c.MaxH}
}

func (t *tile) Pointer(e tw.PointerEvent) {
	on := paint.XYWH(0, 0, t.Size().W, t.Size().H).Contains(paint.Point{X: e.X, Y: e.Y})
	was := t.pressed
	t.pressed = on && (e.Kind == tw.PointerDown || e.Kind == tw.PointerMove && was)
	if t.pressed != was {
		t.MarkPaint()
	}
	if was && on && e.Kind == tw.PointerUp {
		t.home.show(t)
	}
}

func (t *tile) Paint(c *paint.Canvas) {
	th, s := t.Theme(), t.Size()
	col := &th.Colors
	back := col.Key
	if t.pressed {
		back = col.SurfacePressed
	}
	c.RRect(paint.XYWH(0, 0, s.W, s.H), th.Px(28), back)

	badge, top := th.Px(108), th.Px(18)
	c.RRect(paint.XYWH((s.W-badge)/2, top, badge, badge), th.Px(32), col.Primary)
	c.Icon(t.picture, (s.W-t.picture.Size)/2, top+(badge-t.picture.Size)/2, col.OnPrimary)

	f := th.Fonts[tw.LabelLarge]
	c.Text(f, (s.W-f.Width(t.name))/2, top+badge+th.Px(12), t.name, col.OnSurface)
}

// status is the line at the bottom of a tile. It is a widget of its own, so
// that the rest isn't repainted every second.
type status struct {
	tw.Node
	text, next []byte
}

// update asks the app for its line, and returns whether it has one.
func (s *status) update(t *tile) bool {
	if t.page == nil {
		return false
	}
	from, ok := t.page.child.(teller)
	if !ok {
		return false
	}
	s.next = from.Status(s.next[:0])
	if !bytes.Equal(s.text, s.next) {
		s.text, s.next = s.next, s.text
		s.MarkPaint()
	}
	return len(s.text) > 0
}

func (s *status) Layout(c tw.Constraints) tw.Size { return tw.Size{W: c.MaxW, H: c.MaxH} }

func (s *status) Paint(c *paint.Canvas) {
	f := s.Theme().Fonts[tw.BodySmall]
	x := s.Size().W
	for _, b := range s.text {
		x -= f.RuneWidth(rune(b))
	}
	x /= 2
	for _, b := range s.text {
		x = c.Rune(f, x, 0, rune(b), s.Theme().Colors.Primary)
	}
}
