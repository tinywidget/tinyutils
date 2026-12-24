// Package ui is the calculator's page.
package ui

import (
	tw "github.com/tinywidget/tinywidget"

	"tinyutils/calculator/calc"
	"tinyutils/look"
)

// Page is the whole app.
type Page struct {
	tw.Scaffold
	calc    calc.Calculator
	display display
}

// New builds the app.
func New() *Page {
	p := &Page{}
	p.show()
	p.Body = &tw.Builder{Builder: func(t *tw.Theme) tw.Widget {
		return &tw.Padding{
			Padding: tw.EdgeInsets{Left: t.Px(8), Top: t.Px(4), Right: t.Px(8), Bottom: t.Px(8)},
			Child: &tw.Column{
				CrossAxisAlignment: tw.CrossAxisStretch,
				Children: []tw.Widget{
					&tw.Row{Children: []tw.Widget{&look.BackButton{}, &tw.Spacer{}, &look.ThemeButton{}}},
					&p.display,
					&tw.Expanded{Child: newKeypad(p.Press)},
				},
			},
		}
	}}
	return p
}

// Press does what a key says.
func (p *Page) Press(k calc.Key) {
	p.calc.Press(k)
	p.show()
}

func (p *Page) show() {
	p.display.set(p.calc.Expression(), p.calc.Display(), p.calc.Err() != nil)
}

// Type is Press for a PC's keyboard.
func (p *Page) Type(r rune) {
	switch {
	case r >= '0' && r <= '9', r == '+', r == '-', r == '*', r == '/', r == '=', r == '%', r == '.':
		p.Press(calc.Key(r))
	case r == ',':
		p.Press(calc.Point)
	case r == '\n':
		p.Press(calc.Equals)
	case r == '\b':
		p.Press(calc.Backspace)
	case r == 'c' || r == 'C' || r == 0x7F:
		p.Press(calc.Clear)
	}
}

// Icon draws the app's icon for the launcher.
func Icon(p *look.Pen) {
	p.Line(20, 16, 14, 16, 18)
	p.Line(20, 14, 14, 18, 14)
	p.Line(20, 14, 18, 18, 18)
	p.Erase = true
	p.Line(4, 10, 9.5, 22, 9.5)
	for i := range 9 {
		p.Dot(float32(10+i%3*6), float32(15.5+float32(i/3)*4.7), 1.7)
	}
}

// Number is what the display shows.
func (p *Page) Number() string { return p.display.number }
