package look

import (
	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"
)

// Choice is a switch between two things that have names. It leaves the icons
// out if there is no room for both.
type Choice struct {
	tw.Node
	Labels    [2]string
	Icons     [2]*paint.Icon
	Chosen    int // change it with Choose
	OnChanged func()
}

// Choose picks one of the two.
func (m *Choice) Choose(i int) {
	if m.Chosen == i {
		return
	}
	m.Chosen = i
	m.MarkPaint()
	if m.OnChanged != nil {
		m.OnChanged()
	}
}

func (m *Choice) Layout(c tw.Constraints) tw.Size {
	return tw.Size{W: c.MaxW, H: m.Theme().ButtonHeight}
}

func (m *Choice) Pointer(e tw.PointerEvent) {
	if e.Kind == tw.PointerDown {
		if e.X < m.Size().W/2 {
			m.Choose(0)
		} else {
			m.Choose(1)
		}
	}
}

func (m *Choice) Paint(c *paint.Canvas) {
	s, col := m.Size(), &m.Theme().Colors
	c.RRect(paint.XYWH(0, 0, s.W, s.H), s.H/2, col.SurfaceContainer)
	m.half(c, 0)
	m.half(c, 1)
}

// iconRoom is how wide an icon is with the gap after it, or 0 without icons.
func (m *Choice) iconRoom() int {
	t := m.Theme()
	room, f := t.IconSize+t.Px(8), t.Fonts[tw.LabelLarge]
	if max(f.Width(m.Labels[0]), f.Width(m.Labels[1]))+room+t.Px(24) > m.Size().W/2 {
		return 0
	}
	return room
}

func (m *Choice) half(c *paint.Canvas, i int) {
	t := m.Theme()
	w, h, front := m.Size().W/2, m.Size().H, t.Colors.OnSurfaceVariant
	x := i * w
	if i == m.Chosen {
		gap := t.Px(4)
		c.RRect(paint.Rect{X0: x + gap, Y0: gap, X1: x + w - gap, Y1: h - gap}, h/2, t.Colors.Primary)
		front = t.Colors.OnPrimary
	}
	f := t.Fonts[tw.LabelLarge]
	icon, label := t.Icon(m.Icons[i]), m.Labels[i]
	room := m.iconRoom()
	x += (w - room - f.Width(label)) / 2
	if room > 0 {
		c.Icon(icon, x, (h-icon.Size)/2, front)
	}
	c.Text(f, x+room, (h-f.Height())/2, label, front)
}
