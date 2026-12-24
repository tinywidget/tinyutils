package ui

import (
	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"
	"github.com/tinywidget/tinywidget/paint/icons"
)

// item is something to choose, with an explanation that may be empty.
type item struct{ name, note string }

// choices is a page with a list of items.
type choices struct {
	tw.Scaffold
	list    *tw.ListView
	items   []item
	chosen  int
	picked  func(i int)
	onClose func()
}

func (c *choices) Unmount() { c.onClose() }

// row makes the row for item i, or changes one that has scrolled away.
func (c *choices) row(i int, old tw.Widget) tw.Widget {
	r, _ := old.(*choice)
	if r == nil {
		r = &choice{page: c}
	}
	r.i, r.pressed = i, false
	return r
}

// reveal scrolls until the chosen item can be seen, with others around it.
func (c *choices) reveal() {
	if c.App() == nil {
		return
	}
	row, h := c.Theme().TileHeight, c.list.Size().H
	if (c.chosen+1)*row > h {
		c.list.ScrollTo((c.chosen+1)*row - (h+row)/2)
	}
}

// choice is a row. The chosen one has another colour and a mark.
type choice struct {
	tw.Node
	page    *choices
	i       int
	pressed bool
}

func (r *choice) Layout(c tw.Constraints) tw.Size { return tw.Size{W: c.MaxW, H: c.MaxH} }

func (r *choice) Pointer(e tw.PointerEvent) {
	if tapped(&r.Node, e, &r.pressed) {
		r.page.picked(r.i)
	}
}

func (r *choice) Paint(c *paint.Canvas) {
	t, s, it := r.Theme(), r.Size(), r.page.items[r.i]
	col := &t.Colors
	if r.pressed {
		c.Fill(paint.XYWH(0, 0, s.W, s.H), col.SurfacePressed)
	}
	front := col.OnSurface
	if r.i == r.page.chosen {
		front = col.Primary
		icon := t.Icon(icons.Check)
		c.Icon(icon, t.Px(14), (s.H-icon.Size)/2, front)
	}
	f := t.Fonts[tw.BodyMedium]
	y := (s.H - f.Height()) / 2
	c.Text(f, t.Px(14)+t.IconSize+t.Px(14), y, it.name, front)
	c.Text(f, s.W-t.Px(24)-f.Width(it.note), y, it.note, col.OnSurfaceVariant)
}

// tapped follows a finger on a widget that looks different while pressed. It
// returns true when the finger lifts there.
func tapped(n *tw.Node, e tw.PointerEvent, pressed *bool) bool {
	on := paint.XYWH(0, 0, n.Size().W, n.Size().H).Contains(paint.Point{X: e.X, Y: e.Y})
	was := *pressed
	*pressed = on && (e.Kind == tw.PointerDown || e.Kind == tw.PointerMove && was)
	if *pressed != was {
		n.MarkPaint()
	}
	return was && on && e.Kind == tw.PointerUp
}
