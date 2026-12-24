package ui

import (
	"unicode/utf8"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"
	"github.com/tinywidget/tinywidget/paint/fonts"
)

// display shows the calculation, and below it the number in the biggest font
// that has room for it.
type display struct {
	tw.Node
	expression, number string
	failed             bool // number is a message
}

func (d *display) set(expression, number string, failed bool) {
	d.expression, d.number, d.failed = expression, number, failed
	d.MarkPaint()
}

func (d *display) Layout(c tw.Constraints) tw.Size {
	t := d.Theme()
	h := t.Fonts[tw.BodyMedium].Height() + t.Fonts[tw.DisplayLarge].Height() + t.Px(24)
	return tw.Size{W: c.MaxW, H: h}
}

func (d *display) Paint(c *paint.Canvas) {
	t := d.Theme()
	small, big := t.Fonts[tw.BodyMedium], t.Fonts[tw.DisplayLarge]
	left, right := t.Px(6), d.Size().W-t.Px(6)

	// Of a long calculation, show the end.
	s := d.expression
	if small.Width(s) > right-left {
		for small.Width(s)+small.Width("…") > right-left {
			_, n := utf8.DecodeRuneInString(s)
			s = s[n:]
		}
		c.Text(small, right-small.Width(s)-small.Width("…"), 0, "…", t.Colors.OnSurfaceVariant)
	}
	c.Text(small, right-small.Width(s), 0, s, t.Colors.OnSurfaceVariant)

	f, col := numberFont(big, d.number, right-left), t.Colors.OnSurface
	if d.failed {
		f, col = t.Fonts[tw.TitleLarge], t.Colors.Error
	}
	y := small.Height() + t.Px(4) + (big.Height()-f.Height())/2
	c.Text(f, right-f.Width(d.number), y, d.number, col)
}

// numberFont returns the biggest font in which s is at most width wide. They
// have to be no bigger than the theme's, and the last one is taken anyway.
func numberFont(biggest *paint.Font, s string, width int) *paint.Font {
	for _, f := range [...]*paint.Font{fonts.Regular64, fonts.Regular48, font40, font30} {
		if f.Height() <= biggest.Height() && f.Width(s) <= width {
			return f
		}
	}
	return font30
}
