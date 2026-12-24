package ui

import (
	"time"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"

	"tinyutils/timer/timing"
)

const (
	flashTime = 500 * time.Millisecond // light and dark take turns
	// A tap that was meant for something else, just when the time was up,
	// doesn't stop the alarm.
	deafTime = 600 * time.Millisecond
)

// alarm is the Signal for the eye: it covers the screen and flashes.
type alarm struct {
	tw.Node
	shown *tw.Value[bool]
	onTap func()

	since time.Duration // the end
	text  []byte        // the same, to read
}

func (a *alarm) Start() { a.shown.Set(true) }
func (a *alarm) Stop()  { a.shown.Set(false) }

func (a *alarm) show(since time.Duration) {
	flashes := a.since/flashTime != since/flashTime
	a.since = since
	if flashes || len(a.text) == 0 { // seconds change together with a flash
		a.text = timing.Append(a.text[:0], since)
		a.MarkPaint()
	}
}

func (a *alarm) Layout(c tw.Constraints) tw.Size { return tw.Size{W: c.MaxW, H: c.MaxH} }

func (a *alarm) Opaque() bool { return true }

func (a *alarm) Pointer(e tw.PointerEvent) {
	if e.Kind == tw.PointerUp && a.since > deafTime {
		a.onTap()
	}
}

func (a *alarm) Paint(c *paint.Canvas) {
	t, s := a.Theme(), a.Size()
	back, front := t.Colors.Primary, t.Colors.OnPrimary
	if a.since/flashTime%2 == 1 {
		back, front = t.Colors.Surface, t.Colors.Primary
	}
	c.Fill(paint.XYWH(0, 0, s.W, s.H), back)

	big, digits, small := t.Fonts[tw.DisplayLarge], bigFont(t), t.Fonts[tw.TitleLarge]
	y := s.H/2 - digits.Height()/2 - t.Px(30) - big.Height()
	centred(c, big, s.W, y, "Time's up", front)
	y = s.H/2 - digits.Height()/2
	text(c, digits, (s.W-width(digits, a.text))/2, y, a.text, front)
	centred(c, small, s.W, y+digits.Height(), "ago", front)
	centred(c, small, s.W, s.H-t.Px(90), "Tap to stop", front)
}

func centred(c *paint.Canvas, f *paint.Font, w, y int, s string, col paint.Color) {
	c.Text(f, (w-f.Width(s))/2, y, s, col)
}
