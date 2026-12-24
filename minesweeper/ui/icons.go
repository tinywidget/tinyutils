package ui

import "tinyutils/look"

var mineIcon = look.Icon(Icon)

// Icon draws a mine, which is also the app's icon for the launcher.
func Icon(p *look.Pen) {
	p.Dot(16, 16, 9)
	p.Line(3, 16, 3, 16, 29)
	p.Line(3, 3, 16, 29, 16)
	p.Line(3, 7, 7, 25, 25)
	p.Line(3, 25, 7, 7, 25)
	p.Erase = true
	p.Dot(13, 13, 2.5)
}

// On a cell, a flag has two colours and so needs two icons.
var (
	poleIcon  = look.Icon(pole)
	clothIcon = look.Icon(cloth)
	flagIcon  = look.Icon(func(p *look.Pen) { pole(p); cloth(p) })
)

func pole(p *look.Pen) {
	p.Line(2.5, 10, 4, 10, 27)
	p.Line(3, 6, 27.5, 16, 27.5)
}

func cloth(p *look.Pen) {
	for y := float32(5); y <= 17; y++ {
		p.Line(1.8, 12.2, y, 25, 11)
	}
}

var crossIcon = look.Icon(func(p *look.Pen) {
	p.Line(3, 4, 4, 28, 28)
	p.Line(3, 28, 4, 4, 28)
})

var shovelIcon = look.Icon(func(p *look.Pen) {
	p.Line(3, 12, 20, 24, 8)
	p.Line(3, 20.5, 4.5, 27.5, 11.5)
	p.Line(10, 11, 21, 9, 23)
	p.Line(5, 8, 24, 5.5, 26.5)
})
