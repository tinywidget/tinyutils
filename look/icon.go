package look

import "github.com/tinywidget/tinywidget/paint"

// Icon makes an icon in the toolkit's two sizes. draw works on a square of
// 32 x 32.
func Icon(draw func(p *Pen)) *paint.Icon {
	icon := IconOf(32, draw)
	icon.Small = IconOf(24, draw)
	return icon
}

const maxIcon = 48

// iconPixels is where icons are drawn. With a new piece of memory for each, the
// finished icons would lie between the pieces, and leave only small gaps when
// those are free again: on the Guition board no 5 KB in one piece, of 88 KB.
var iconPixels [maxIcon * maxIcon]uint16

// IconOf makes an icon of size x size pixels, which has to be an even number,
// and at most 48.
func IconOf(size int, draw func(p *Pen)) *paint.Icon {
	pix := iconPixels[:size*size]
	p := &Pen{canvas: paint.NewCanvas(pix, size, size), scale: float32(size) / 32}
	p.canvas.Fill(p.canvas.Clip, paint.Hex(0))
	draw(p)
	bits := make([]byte, size*size/2)
	for i, c := range pix {
		cover := byte(c >> 7 & 15) // of the 6 bits of green, the upper 4
		bits[i/2] |= cover << (4 * (1 - i%2))
	}
	return &paint.Icon{Size: size, Bits: string(bits)}
}

// Pen draws an icon.
type Pen struct {
	Erase  bool // makes what is drawn next a hole
	canvas paint.Canvas
	scale  float32
}

// Dot is a filled circle.
func (p *Pen) Dot(x, y, radius float32) { p.Line(2*radius, x, y) }

// Line goes through points, given as x, y, x, y and so on.
func (p *Pen) Line(width float32, xy ...float32) {
	points := make([]paint.PointF, len(xy)/2)
	for i := range points {
		points[i] = paint.PointF{X: xy[2*i] * p.scale, Y: xy[2*i+1] * p.scale}
	}
	colour := paint.Hex(0xFFFFFF)
	if p.Erase {
		colour = paint.Hex(0)
	}
	p.canvas.Polyline(points, width*p.scale, colour)
}
