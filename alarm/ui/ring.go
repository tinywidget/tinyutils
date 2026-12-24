package ui

import (
	"time"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"

	"tinyutils/look"
)

const (
	flashTime = 500 * time.Millisecond // light and dark take turns
	// A tap that was meant for something else, just when the alarm came, does
	// nothing.
	deafTime = 600 * time.Millisecond
)

// ring is a page above all others that flashes, with two buttons.
type ring struct {
	tw.Node
	page         *Page
	up           bool // it is on the screen
	silent       bool // since soundTime
	began        time.Time
	lit          bool
	text         string
	stop, snooze *look.SoftButton
}

func (r *ring) start(now time.Time, text string) {
	if r.stop == nil {
		r.stop = look.NewSoftButton("Stop", func() { r.tapped(false) })
		r.snooze = look.NewSoftButton("Snooze 5 min", func() { r.tapped(true) })
	}
	r.up, r.silent, r.began, r.lit, r.text = true, false, now, true, text
	r.page.app.Push(r)
}

func (r *ring) tapped(snooze bool) {
	if !r.up || r.page.app.Clock().Sub(r.began) < deafTime {
		return
	}
	r.up = false
	r.page.app.Pop()
	r.page.stop(snooze)
}

// Unmount is also called when Escape on a PC closes the page.
func (r *ring) Unmount() {
	if r.up {
		r.up = false
		r.page.stop(false)
	}
}

func (r *ring) tick(now time.Time) {
	since := now.Sub(r.began)
	if lit := since/flashTime%2 == 0; lit != r.lit {
		r.lit = lit
		r.MarkPaint()
	}
	if since > soundTime && !r.silent {
		r.silent = true
		for _, s := range r.page.signals {
			s.Stop()
		}
	}
}

func (r *ring) ChildCount() int { return 2 }
func (r *ring) ChildAt(i int) tw.Widget {
	if i == 0 {
		return r.snooze
	}
	return r.stop
}

func (r *ring) Layout(c tw.Constraints) tw.Size {
	t := r.Theme()
	side, gap := t.Px(24), t.Px(16)
	high := t.ButtonHeight * 5 / 4
	y := c.MaxH - side - 2*high - gap
	for i := range 2 {
		w := r.ChildAt(i)
		tw.LayoutChild(w, tw.Tight(c.MaxW-2*side, high))
		tw.PlaceChild(w, side, y+i*(high+gap))
	}
	return tw.Size{W: c.MaxW, H: c.MaxH}
}

func (r *ring) Opaque() bool { return true }

func (r *ring) Paint(c *paint.Canvas) {
	t, s := r.Theme(), r.Size()
	back, front := t.Colors.Primary, t.Colors.OnPrimary
	if !r.lit {
		back, front = t.Colors.Surface, t.Colors.Primary
	}
	c.Fill(paint.XYWH(0, 0, s.W, s.H), back)
	big, small := t.Fonts[tw.DisplayLarge], t.Fonts[tw.TitleLarge]
	y := s.H/3 - big.Height()/2
	c.Text(small, (s.W-small.Width("Alarm"))/2, y-small.Height()-t.Px(8), "Alarm", front)
	c.Text(big, (s.W-big.Width(r.text))/2, y, r.text, front)
}
