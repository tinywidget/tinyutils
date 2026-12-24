package ui

import (
	"tinyutils/look"
	"tinyutils/solitaire/klondike"

	"github.com/tinywidget/tinywidget/paint"
)

// The fonts have no characters for the suits.
var suits = [klondike.Suits]func(p *look.Pen){spade, heart, club, diamond}

func spade(p *look.Pen) {
	p.Dot(9.5, 18, 6.5)
	p.Dot(22.5, 18, 6.5)
	fan(p, 16, 3, 5, 27, 15)
	stem(p)
}

func heart(p *look.Pen) {
	p.Dot(9.5, 11, 6.5)
	p.Dot(22.5, 11, 6.5)
	fan(p, 16, 28, 5, 27, 14)
}

func club(p *look.Pen) {
	p.Dot(16, 9, 6.5)
	p.Dot(9, 18.5, 6.5)
	p.Dot(23, 18.5, 6.5)
	p.Dot(16, 16, 4)
	stem(p)
}

func diamond(p *look.Pen) {
	fan(p, 16, 3, 7, 25, 16)
	fan(p, 16, 29, 7, 25, 16)
}

func stem(p *look.Pen) {
	p.Line(3, 16, 16, 16, 27)
	p.Line(2.5, 11.5, 28, 20.5, 28)
}

// fan fills a triangle with lines from its tip to a level line.
func fan(p *look.Pen, tipX, tipY, x0, x1, y float32) {
	for x := x0; x <= x1; x++ {
		p.Line(2, tipX, tipY, x, y)
	}
}

// Icon draws a card, which is also the app's icon for the launcher.
func Icon(p *look.Pen) {
	for x := float32(8); x <= 24; x++ {
		p.Line(4, x, 5, x, 27)
	}
	p.Erase = true
	p.Dot(12.8, 13.5, 3.4)
	p.Dot(19.2, 13.5, 3.4)
	fan(p, 16, 22.5, 10.5, 21.5, 15)
}

var cardIcon = look.Icon(Icon)

// pictures are the suits in the two sizes that fit the cards.
type pictures struct {
	small, big [klondike.Suits]*paint.Icon
}

func (p *pictures) make(small, big int) {
	if p.big[0] != nil && p.big[0].Size == big {
		return
	}
	for i, draw := range suits {
		p.small[i], p.big[i] = look.IconOf(small, draw), look.IconOf(big, draw)
	}
}
