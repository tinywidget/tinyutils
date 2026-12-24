package ui

import (
	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"

	"tinyutils/look"
)

// tile is a widget of its own, because the toolkit repaints whole widgets. It
// has half of the gap to the next tile on each side, so it can grow a little.
type tile struct {
	tw.Node
	power uint8 // of 2; 0 is no tile
	more  int   // pixels it is bigger on each side than usual, or less than 0
}

func (w *tile) Layout(c tw.Constraints) tw.Size { return tw.Size{W: c.MaxW, H: c.MaxH} }

func (w *tile) Paint(c *paint.Canvas) {
	if w.power == 0 {
		return
	}
	t, s := w.Theme(), w.Size()
	inset := t.Px(gap)/2 - w.more
	back, front := colours(w.power, look.IsDark(t))
	c.RRect(paint.Rect{X0: inset, Y0: inset, X1: s.W - inset, Y1: s.H - inset}, t.Px(corner), back)
	if 4*inset > s.W { // still too small for a number
		return
	}
	label := labels[w.power]
	f := fit(label, s.W-t.Px(gap+24))
	c.Text(f, (s.W-f.Width(label))/2, (s.H-f.Height())/2, label, front)
}

// fit returns the biggest font for a number.
func fit(label string, width int) *paint.Font {
	for _, f := range [...]*paint.Font{font52, font40, font32, font26, font20} {
		// At least two digits, so that a 2 isn't bigger than a 16.
		if max(f.Width(label), 2*f.RuneWidth('0')) <= width {
			return f
		}
	}
	return font16
}

var labels = [...]string{
	"", "2", "4", "8", "16", "32", "64", "128", "256", "512", "1024", "2048",
	"4096", "8192", "16384", "32768", "65536", "131072",
}

var (
	black, white = paint.Hex(0x26211C), paint.Hex(0xFFFFFF)

	// tints are for 2, 4, 8 and so on. All tiles after 4096 look like that.
	tints = [...]struct {
		back  paint.Color
		front *paint.Color
	}{
		{paint.Hex(0xFFFAF2), &black},
		{paint.Hex(0xFBE6C4), &black},
		{paint.Hex(0xFCC88A), &black},
		{paint.Hex(0xF8A95C), &black},
		{paint.Hex(0xF08048), &black},
		{paint.Hex(0xCC4310), &white},
		{paint.Hex(0xF7DC6F), &black},
		{paint.Hex(0xE9BC1B), &black},
		{paint.Hex(0x9CCB4A), &black},
		{paint.Hex(0x237A34), &white},
		{paint.Hex(0x1864AB), &white},
		{paint.Hex(0x6741D9), &white},
	}
	// The palest ones would be glaring in the dark.
	darkTwo, darkFour = paint.Hex(0x5C4F42), paint.Hex(0x7A6248)
)

func colours(power uint8, dark bool) (back, front paint.Color) {
	switch {
	case dark && power == 1:
		return darkTwo, white
	case dark && power == 2:
		return darkFour, white
	}
	c := &tints[min(int(power), len(tints))-1]
	return c.back, *c.front
}
