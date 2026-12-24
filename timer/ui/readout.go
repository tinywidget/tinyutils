package ui

import (
	"bytes"
	"time"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"
	"github.com/tinywidget/tinywidget/paint/fonts"

	"tinyutils/timer/timing"
)

// readout shows a time in large digits, or smaller ones if there is no room. It changes in every frame, so it uses
// the same memory again and again, and never makes a string.
type readout struct {
	tw.Node
	text, next []byte
	font       *paint.Font
	dimmed     bool
}

func (r *readout) show(d time.Duration, hundredths bool) {
	if hundredths {
		r.next = timing.AppendHundredths(r.next[:0], d)
	} else {
		r.next = timing.Append(r.next[:0], d)
	}
	if bytes.Equal(r.text, r.next) {
		return
	}
	longer := len(r.text) != len(r.next)
	r.text, r.next = r.next, r.text
	if longer {
		r.MarkLayout()
	} else {
		r.MarkPaint()
	}
}

func (r *readout) dim(dimmed bool) {
	if r.dimmed != dimmed {
		r.dimmed = dimmed
		r.MarkPaint()
	}
}

func (r *readout) Layout(c tw.Constraints) tw.Size {
	r.font = bigFont(r.Theme())
	if width(r.font, r.text) > c.MaxW {
		r.font = r.Theme().Fonts[tw.DisplayLarge]
	}
	return tw.Size{W: width(r.font, r.text), H: r.font.Height()}
}

func (r *readout) Paint(c *paint.Canvas) {
	col := &r.Theme().Colors
	front := col.OnSurface
	if r.dimmed {
		front = col.OnSurfaceVariant
	}
	text(c, r.font, 0, 0, r.text, front)
}

// bigFont is for the time.
func bigFont(t *tw.Theme) *paint.Font {
	if t.Scale < 1 {
		return fonts.Regular64
	}
	return font88
}

// text is paint.Canvas.Text for ASCII that isn't a string.
func text(c *paint.Canvas, f *paint.Font, x, y int, s []byte, col paint.Color) {
	for _, b := range s {
		x = c.Rune(f, x, y, rune(b), col)
	}
}

func width(f *paint.Font, s []byte) (w int) {
	for _, b := range s {
		w += f.RuneWidth(rune(b))
	}
	return
}
