package ui

import "tinyutils/look"

// Icon draws a box of nine cells, some of them filled. It is for the launcher.
func Icon(p *look.Pen) {
	for _, at := range []float32{4, 12, 20, 28} {
		w := float32(1.5)
		if at == 4 || at == 28 {
			w = 3
		}
		p.Line(w, at, 4, at, 28)
		p.Line(w, 4, at, 28, at)
	}
	for _, at := range [][2]float32{{8.5, 8.5}, {23.5, 8.5}, {16, 16}, {8.5, 23.5}} {
		p.Dot(at[0], at[1], 2.2)
	}
}

var undoIcon = look.Icon(func(p *look.Pen) {
	p.Line(3, 11, 5, 5, 11, 11, 17)
	p.Line(3, 6, 11, 19, 11, 23, 12.2, 26, 15, 27, 18.5, 26, 22, 23, 24.8, 19, 26, 11, 26)
})

var pencilIcon = look.Icon(func(p *look.Pen) {
	p.Line(6.5, 11, 21, 23, 9)
	p.Line(2.5, 6, 26, 8, 18.5)
	p.Line(2.5, 6, 26, 13.5, 24)
	p.Line(3, 7, 25, 11, 21)
	p.Erase = true
	p.Line(1.8, 18, 9, 23, 14)
})
