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
					&tw.Row{MainAxisAlignment: tw.MainAxisEnd, Children: []tw.Widget{look.ThemeButton()}},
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
