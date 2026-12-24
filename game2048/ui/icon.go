package ui

import "tinyutils/look"

// Icon draws four tiles, one of them with a 2. It is for the launcher.
func Icon(p *look.Pen) {
	for _, at := range [][2]float32{{4, 4}, {18, 4}, {4, 18}, {18, 18}} {
		x, y := at[0]+2, at[1]+2
		for d := float32(0); d <= 6; d += 2 {
			p.Line(4, x, y+d, x+6, y+d)
		}
	}
	p.Erase = true
	p.Line(1.6, 20.8, 21, 21.6, 19.9, 23, 19.5, 24.4, 19.9, 25, 21, 24.4, 22.5, 20.8, 26.3, 25.3, 26.3)
}
