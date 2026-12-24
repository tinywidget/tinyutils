// Package ui has the pages of the unit converter.
package ui

import (
	tw "github.com/tinywidget/tinywidget"

	"tinyutils/converter/units"
	"tinyutils/keep"
	"tinyutils/look"
)

// Page is the whole app.
type Page struct {
	tw.Scaffold
	conv     *units.Converter
	save     func() []byte
	category categoryButton
	sides    [2]side
	pad      *keypad
	open     *choices // the list above it, or nil
}

// New builds the app, as it was when something was last changed.
func New() *Page {
	p := &Page{conv: units.Load(keep.Load(keep.Converter))}
	p.save = p.conv.Save
	p.category.onTap = p.chooseCategory
	for i := range p.sides {
		p.sides[i].onTap = func() { p.chooseUnit(i) }
	}
	p.pad = newKeypad(p.Press)
	p.show()
	p.Body = &tw.Builder{Builder: p.build}
	return p
}

func (p *Page) build(t *tw.Theme) tw.Widget {
	return &tw.Padding{
		Padding: tw.EdgeInsets{Left: t.Px(8), Top: t.Px(4), Right: t.Px(8), Bottom: t.Px(8)},
		Child: &tw.Column{
			CrossAxisAlignment: tw.CrossAxisStretch,
			Children: []tw.Widget{
				&tw.Row{Children: []tw.Widget{&look.BackButton{}, &tw.Expanded{Child: &p.category}, &look.ThemeButton{}}},
				&tw.SizedBox{Height: t.Px(8)},
				&tw.Row{Children: []tw.Widget{
					&tw.Expanded{Child: &tw.Column{
						Spacing:  t.Px(8),
						Children: []tw.Widget{&p.sides[0], &p.sides[1]},
					}},
					&tw.IconButton{Icon: swapIcon, OnPressed: p.swap},
				}},
				&tw.SizedBox{Height: t.Px(8)},
				&tw.Expanded{Child: p.pad},
			},
		},
	}
}

// show puts everything on the screen that may have changed.
func (p *Page) show() {
	c := p.conv
	p.category.set(c.Kind().Name)
	result, ok := c.Result()
	p.sides[0].set(c.Unit(0), c.Input(), false)
	p.sides[1].set(c.Unit(1), result, !ok)
	p.pad.allowSign(c.Kind().Negative)
}

func (p *Page) changed() {
	p.show()
	keep.Later(keep.Converter, p.save)
}

// Press does what a key says.
func (p *Page) Press(k units.Key) {
	if p.conv.Press(k) {
		p.changed()
	}
}

func (p *Page) swap() {
	p.conv.Swap()
	p.changed()
}

// Type is Press for a PC's keyboard.
func (p *Page) Type(r rune) {
	if p.App() == nil || p.open != nil {
		return
	}
	switch {
	case r >= '0' && r <= '9', r == '.', r == '\b':
		p.Press(units.Key(r))
	case r == ',':
		p.Press(units.Point)
	case r == '-':
		p.Press(units.Sign)
	case r == 'c' || r == 'C' || r == 0x7F:
		p.Press(units.Clear)
	}
}

func (p *Page) chooseCategory() {
	names := make([]item, len(units.Categories))
	for i := range names {
		names[i].name = units.Categories[i].Name
	}
	p.choose("Convert", names, p.conv.Category, func(i int) { p.conv.SetCategory(i) })
}

func (p *Page) chooseUnit(side int) {
	k := p.conv.Kind()
	names := make([]item, len(k.Units))
	for i, u := range k.Units {
		names[i] = item{u.Name, u.Symbol}
	}
	p.choose(k.Name, names, p.conv.Chosen(side), func(i int) { p.conv.Choose(side, i) })
}

// choose shows a page with a list to pick from.
func (p *Page) choose(title string, items []item, chosen int, picked func(i int)) {
	app := p.App()
	c := &choices{items: items, chosen: chosen, onClose: func() { p.open = nil }}
	c.picked = func(i int) {
		app.Pop()
		picked(i)
		p.changed()
	}
	c.list = &tw.ListView{ItemCount: len(items), ItemBuilder: c.row, Separated: true}
	c.AppBar, c.Body = &tw.AppBar{Title: title}, c.list
	p.open = c
	app.Push(c)
	// Once the page has a size, bring the chosen one into view.
	app.Post(c.reveal)
}
