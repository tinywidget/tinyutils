package look

import (
	"math"
	"time"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"
)

// Wheel picks a number from 0 to Count-1. It turns with the finger, glides on
// and stops at a number. A tap above or below the middle turns it by one.
type Wheel struct {
	tw.Node
	Count   int
	Changed func()             // may be nil
	Text    func(n int) string // what stands for n; two digits if nil

	pos    float32 // the number in the middle; may be past the ends
	target float32 // a whole number where it glides to

	held, dragged bool
	gliding       bool // when the finger landed
	from, y       int  // where that was, and where it is
	speed         float32
	last          time.Time // that it moved
	frames        Frames
}

func (w *Wheel) Mount() {
	if w.frames.Each == nil { // making it takes memory
		w.frames.Each = w.move
	}
}

const wheelRows = 3

func (w *Wheel) row() int { return w.Theme().Px(80) }

func (w *Wheel) Layout(c tw.Constraints) tw.Size {
	return tw.Size{W: c.MaxW, H: wheelRows * w.row()}
}

// Value is the number in the middle, or that will be there soon.
func (w *Wheel) Value() int { return w.wrap(int(round(w.target))) }

func (w *Wheel) wrap(n int) int { return (n%w.Count + w.Count) % w.Count }

func round(x float32) float32 { return float32(math.Round(float64(x))) }

// TurnTo glides to a number, the short way.
func (w *Wheel) TurnTo(n int, now time.Time) {
	d := w.wrap(n - w.Value())
	if d > w.Count/2 {
		d -= w.Count
	}
	w.glide(round(w.target)+float32(d), now)
}

func (w *Wheel) glide(to float32, now time.Time) {
	w.target, w.last = to, now
	w.frames.Start(w.App())
	w.tell()
}

func (w *Wheel) tell() {
	if w.Changed != nil {
		w.Changed()
	}
}

// Set puts a number in the middle at once.
func (w *Wheel) Set(n int) {
	w.pos, w.target = float32(n), float32(n)
	w.MarkPaint()
	w.tell()
}

// Turning reports whether it still glides.
func (w *Wheel) Turning() bool { return w.pos != w.target }

// move turns the wheel after the finger let go. It returns whether it has to be
// called again.
func (w *Wheel) move(now time.Time) bool {
	if w.held || w.pos == w.target {
		return false
	}
	dt := float32(now.Sub(w.last).Seconds())
	w.last = now
	w.pos += (w.target - w.pos) * min(dt*10, 1)
	if d := w.target - w.pos; d < 0.01 && d > -0.01 {
		w.pos = float32(w.Value())
		w.target = w.pos
	}
	w.MarkPaint()
	return w.pos != w.target
}

func (w *Wheel) Pointer(e tw.PointerEvent) {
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
		w.tell()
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

func (w *Wheel) Paint(c *paint.Canvas) {
	t, s, row := w.Theme(), w.Size(), w.row()
	col := &t.Colors
	c.RRect(paint.XYWH(0, wheelRows/2*row, s.W, row), t.Px(20), col.Key)
	f := t.Fonts[tw.DisplayLarge]
	first := int(math.Floor(float64(w.pos))) - wheelRows/2
	for i := first; i <= first+wheelRows; i++ {
		off := float32(i) - w.pos // rows from the middle
		y := s.H/2 + int(off*float32(row)) - f.Height()/2
		fade := int(min(max(off, -off), 1) * 20)
		n, front := w.wrap(i), col.OnSurface.Mix(col.Surface, fade)
		if w.Text != nil {
			label := w.Text(n)
			f := t.Fonts[tw.TitleLarge]
			c.Text(f, (s.W-f.Width(label))/2, y+(t.Fonts[tw.DisplayLarge].Height()-f.Height())/2, label, front)
			continue
		}
		x := s.W/2 - f.RuneWidth('0')
		x = c.Rune(f, x, y, rune('0'+n/10), front)
		c.Rune(f, x, y, rune('0'+n%10), front)
	}
}

// HourWheel picks an hour of the day, shown as 14 or as 2 PM.
func HourWheel(twelve bool) *Wheel {
	w := &Wheel{Count: 24}
	if twelve {
		w.Text = func(n int) string { return hours[n] }
	}
	return w
}

var hours = [24]string{
	"12 AM", "1 AM", "2 AM", "3 AM", "4 AM", "5 AM", "6 AM", "7 AM", "8 AM", "9 AM", "10 AM", "11 AM",
	"12 PM", "1 PM", "2 PM", "3 PM", "4 PM", "5 PM", "6 PM", "7 PM", "8 PM", "9 PM", "10 PM", "11 PM",
}
