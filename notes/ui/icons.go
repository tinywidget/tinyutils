package ui

import "tinyutils/look"

// Icon draws a list with two ticks, which is also the app's icon for the
// launcher.
func Icon(p *look.Pen) {
	for _, y := range []float32{7, 17} {
		p.Line(2.5, 3.5, y, 6.5, y+3, 12, y-3.5)
		p.Line(3, 17, y, 28, y)
	}
	p.Dot(7.5, 26.5, 2)
	p.Line(3, 17, 26.5, 28, 26.5)
}

var (
	listIcon = look.Icon(Icon)

	moreIcon = look.Icon(func(p *look.Pen) {
		p.Dot(16, 7, 2.6)
		p.Dot(16, 16, 2.6)
		p.Dot(16, 25, 2.6)
	})

	binIcon = look.Icon(func(p *look.Pen) {
		p.Line(2.5, 6, 8.5, 26, 8.5)
		p.Line(2.5, 12.5, 8, 13.5, 4.5, 18.5, 4.5, 19.5, 8)
		p.Line(2.5, 8, 9, 9.5, 27.5, 22.5, 27.5, 24, 9)
		p.Line(2, 13.2, 13, 13.7, 23)
		p.Line(2, 18.8, 13, 18.3, 23)
	})
)
