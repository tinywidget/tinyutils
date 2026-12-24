package ui

import (
	"math"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"
)

// ring shows a part of a whole as marks in a circle, with Child in the middle.
// Each mark is a widget of its own, so only one of them is repainted at a time.
//
// Loops say "range len(r.marks)", because for "range r.marks" TinyGo 0.45.0
// copies the whole array to the heap, 7 KB in every frame.
type ring struct {
	tw.Node
	Child tw.Widget
	marks [60]mark
}

func (r *ring) ChildCount() int { return len(r.marks) + 1 }

func (r *ring) ChildAt(i int) tw.Widget {
	if i == len(r.marks) {
		return r.Child
	}
	return &r.marks[i]
}

// show lights part of the ring, from 0 to 1. The marks go out one after the
// other, from the top against the clock.
func (r *ring) show(part float32) {
	for i := range len(r.marks) {
		m := &r.marks[i]
		if level := int(min(max(part*float32(len(r.marks))-float32(i), 0), 1) * 32); level != m.level {
			m.level = level
			m.MarkPaint()
		}
	}
}

func (r *ring) dim(dimmed bool) {
	for i := range len(r.marks) {
		if m := &r.marks[i]; m.dimmed != dimmed {
			m.dimmed = dimmed
			m.MarkPaint()
		}
	}
}

func (r *ring) Layout(c tw.Constraints) tw.Size {
	t, s := r.Theme(), tw.Size{W: c.MaxW, H: c.MaxH}
	thick := float32(t.Px(9))
	outer := float32(min(s.W, s.H))/2 - thick
	inner := outer - float32(t.Px(26))
	for i := range len(r.marks) {
		sin, cos := math.Sincos(2 * math.Pi * (float64(i) + 0.5) / float64(len(r.marks)))
		x, y := float32(sin), -float32(cos)
		a := paint.PointF{X: float32(s.W)/2 + x*inner, Y: float32(s.H)/2 + y*inner}
		b := paint.PointF{X: float32(s.W)/2 + x*outer, Y: float32(s.H)/2 + y*outer}
		// The rectangle around it, with room for the round ends.
		left, top := int(min(a.X, b.X)-thick), int(min(a.Y, b.Y)-thick)
		right, bottom := int(max(a.X, b.X)+thick)+1, int(max(a.Y, b.Y)+thick)+1
		m := &r.marks[i]
		m.thick = thick
		m.line[0] = paint.PointF{X: a.X - float32(left), Y: a.Y - float32(top)}
		m.line[1] = paint.PointF{X: b.X - float32(left), Y: b.Y - float32(top)}
		tw.LayoutChild(m, tw.Tight(right-left, bottom-top))
		tw.PlaceChild(m, left, top)
	}
	room := int(2 * (inner - thick))
	n := tw.LayoutChild(r.Child, tw.Constraints{MaxW: room, MaxH: room})
	tw.PlaceChild(r.Child, (s.W-n.W)/2, (s.H-n.H)/2)
	return s
}

type mark struct {
	tw.Node
	line   [2]paint.PointF
	thick  float32
	level  int // from 0 for off to 32 for on
	dimmed bool
}

func (m *mark) Layout(c tw.Constraints) tw.Size { return tw.Size{W: c.MaxW, H: c.MaxH} }

func (m *mark) Paint(c *paint.Canvas) {
	col := &m.Theme().Colors
	on := col.Primary
	if m.dimmed {
		on = col.Outline
	}
	c.Polyline(m.line[:], m.thick, col.OutlineVariant.Mix(on, m.level))
}
