package look

import (
	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"
)

// SoftButton is a TextButton with a background, for what isn't the main
// action.
type SoftButton struct{ tw.TextButton }

// NewSoftButton makes one.
func NewSoftButton(label string, onPressed func()) *SoftButton {
	return &SoftButton{tw.TextButton{Label: label, OnPressed: onPressed}}
}

// Text is what the button says.
func (b *SoftButton) Text() string { return b.Label }

func (b *SoftButton) Paint(c *paint.Canvas) {
	s := b.Size()
	c.RRect(paint.XYWH(0, 0, s.W, s.H), s.H/2, b.Theme().Colors.SurfaceContainer)
	b.TextButton.Paint(c)
}
