package ui

import "tinyutils/look"

// Icon draws the app's icon for the launcher: an arrow each way.
func Icon(p *look.Pen) {
	p.Line(3.5, 4, 11, 27, 11)
	p.Line(3.5, 21, 5, 27, 11, 21, 17)
	p.Line(3.5, 28, 21, 5, 21)
	p.Line(3.5, 11, 15, 5, 21, 11, 27)
}

var swapIcon = look.Icon(func(p *look.Pen) {
	p.Line(3, 11, 4, 11, 27)
	p.Line(3, 5, 10, 11, 4, 17, 10)
	p.Line(3, 21, 5, 21, 28)
	p.Line(3, 15, 22, 21, 28, 27, 22)
})
