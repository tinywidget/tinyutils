package ui

import (
	"math"
	"time"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"
)

// wheel picks a number from 0 to count-1. It turns with the finger, glides on
// and stops at a number. A tap above or below the middle turns it by one.
type wheel struct {
	tw.Node
	count   int
	wake    func() // makes the page call move
	changed func()

	pos    float32 // the number in the middle; may be past the ends
	target float32 // a whole number where it glides to

	held, dragged bool
	gliding       bool // when the finger landed
	from, y       int  // where that was, and where it is
	speed         float32
	last          time.Time // that it moved
}

const wheelRows = 3

func (w *wheel) row() int { return w.Theme().Px(80) }

func (w *wheel) Layout(c tw.Constraints) tw.Size {
	return tw.Size{W: c.MaxW, H: wheelRows * w.row()}
}

// value is the number in the middle, or that will be there soon.
func (w *wheel) value() int { return w.wrap(int(round(w.target))) }

func (w *wheel) wrap(n int) int { return (n%w.count + w.count) % w.count }

func round(x float32) float32 { return float32(math.Round(float64(x))) }

// turnTo glides to a number, the short way.
func (w *wheel) turnTo(n int, now time.Time) {
	d := w.wrap(n - w.value())
	if d > w.count/2 {
		d -= w.count
	}
	w.glide(round(w.target)+float32(d), now)
}

func (w *wheel) glide(to float32, now time.Time) {
	w.target, w.last = to, now
	w.wake()
	w.changed()
}

// move turns the wheel after the finger let go. It returns whether it has to be
// called again.
func (w *wheel) move(now time.Time) bool {
	if w.held || w.pos == w.target {
		return false
	}
	dt := float32(now.Sub(w.last).Seconds())
	w.last = now
	w.pos += (w.target - w.pos) * min(dt*10, 1)
	if d := w.target - w.pos; d < 0.01 && d > -0.01 {
		w.pos = float32(w.value())
		w.target = w.pos
	}
	w.MarkPaint()
	return w.pos != w.target
}

func (w *wheel) Pointer(e tw.PointerEvent) {
	now := w.App().Clock()
	row := float32(w.row())
	switch e.Kind {
	case tw.PointerDown:
		w.held, w.dragged = true, false
		w.gliding = w.pos != w.target
		w.from, w.y, w.speed, w.last = e.Y, e.Y, 0, now
	case tw.PointerMove:
		slop := w.Theme().DragSlop
		if !w.dragged && e.Y-w.from <= slop && w.from-e.Y <= slop {
			return
		}
		w.dragged = true
		if e.Y == w.y {
			return
		}
		moved := float32(w.y-e.Y) / row
		if dt := float32(now.Sub(w.last).Seconds()); dt > 0 {
			w.speed = (w.speed + moved/dt) / 2
		}
		w.pos += moved
		w.target, w.y, w.last = w.pos, e.Y, now
		w.MarkPaint()
		w.changed()
	case tw.PointerUp:
		w.held = false
		switch {
		case w.dragged:
			if now.Sub(w.last) > 100*time.Millisecond {
				w.speed = 0 // it stood still before it let go
			}
			w.glide(round(w.pos+min(max(w.speed*0.2, -12), 12)), now)
		case w.gliding:
			w.glide(round(w.pos), now) // the tap was to stop it
		default:
			w.glide(round(w.pos)+float32(min(max(e.Y/w.row(), 0), wheelRows-1)-wheelRows/2), now)
		}
	default:
		w.held = false
		w.glide(round(w.pos), now)
	}
}

func (w *wheel) Paint(c *paint.Canvas) {
	t, s, row := w.Theme(), w.Size(), w.row()
	col := &t.Colors
	c.RRect(paint.XYWH(0, wheelRows/2*row, s.W, row), t.Px(20), col.Key)
	f := t.Fonts[tw.DisplayLarge]
	first := int(math.Floor(float64(w.pos))) - wheelRows/2
	for i := first; i <= first+wheelRows; i++ {
		off := float32(i) - w.pos // rows from the middle
		y := s.H/2 + int(off*float32(row)) - f.Height()/2
		fade := int(min(max(off, -off), 1) * 20)
		n, x := w.wrap(i), s.W/2-f.RuneWidth('0')
		x = c.Rune(f, x, y, rune('0'+n/10), col.OnSurface.Mix(col.Surface, fade))
		c.Rune(f, x, y, rune('0'+n%10), col.OnSurface.Mix(col.Surface, fade))
	}
}
