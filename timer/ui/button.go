package ui

import (
	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"

	"tinyutils/look"
)

// softButton is a TextButton with a background, for what isn't the main
// action.
type softButton struct{ tw.TextButton }

func newSoftButton(label string, onPressed func()) *softButton {
	return &softButton{tw.TextButton{Label: label, OnPressed: onPressed}}
}

// Text is what the button says.
func (b *softButton) Text() string { return b.Label }

func (b *softButton) Paint(c *paint.Canvas) {
	s := b.Size()
	c.RRect(paint.XYWH(0, 0, s.W, s.H), s.H/2, b.Theme().Colors.SurfaceContainer)
	b.TextButton.Paint(c)
}

var hourglassIcon = look.Icon(func(p *look.Pen) {
	p.Line(3, 7, 4.5, 25, 4.5)
	p.Line(3, 7, 27.5, 25, 27.5)
	p.Line(2.5, 9, 5, 9, 9, 23, 23, 23, 27)
	p.Line(2.5, 23, 5, 23, 9, 9, 23, 9, 27)
	for x := float32(10); x <= 22; x++ { // sand
		p.Line(1.5, x, 26, 16, 20)
	}
})

var stopwatchIcon = look.Icon(Icon)

// Icon draws a stopwatch, which is also the app's icon for the launcher.
func Icon(p *look.Pen) {
	p.Line(3, 12.5, 3, 19.5, 3)
	p.Line(3, 16, 3, 16, 8)
	p.Line(3, 25, 8, 27, 10)
	p.Dot(16, 18, 11.5)
	p.Erase = true
	p.Dot(16, 18, 8.5)
	p.Erase = false
	p.Line(2.5, 16, 18, 16, 12.5)
}
