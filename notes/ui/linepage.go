package ui

import (
	"strings"

	tw "github.com/tinywidget/tinywidget"
)

// linePage shows a whole line, however long, and changes it.
type linePage struct {
	tw.Scaffold
	from   *listPage
	i      int
	before string // when the page opened
	text   *tw.Value[string]
	field  input
	meter  meter
}

func newLinePage(from *listPage, i int) *linePage {
	p := &linePage{from: from, i: i, before: from.of.Lines[i].Text}
	p.text = tw.NewValue(p.before)
	p.field.room, p.field.longest, p.field.meter = p.room, maxLine, &p.meter
	p.field.changed = p.edited
	p.field.prepare("Edit", p.before)
	p.field.OnSubmitted = func(string) { p.App().Pop() }
	p.AppBar = &tw.AppBar{Title: from.of.Title, Actions: []tw.Widget{&tw.IconButton{Icon: binIcon, OnPressed: p.delete}}}
	p.Body = &tw.Builder{Builder: p.build}
	return p
}

func (p *linePage) build(t *tw.Theme) tw.Widget {
	return &tw.Column{
		CrossAxisAlignment: tw.CrossAxisStretch,
		Children: []tw.Widget{
			&tw.Expanded{Child: &tw.SingleChildScrollView{Child: &tw.Padding{
				Padding: tw.Symmetric(t.Px(20), t.Px(16)), Child: &tw.Text{Value: p.text},
			}}},
			&tw.Padding{Padding: tw.Symmetric(t.Px(20), 0), Child: &p.meter},
			&tw.Padding{Padding: tw.All(t.Px(8)), Child: &p.field},
		},
	}
}

func (p *linePage) Unmount() { p.from.line = nil }

// room is how long the text can be: what is free, and what it has already.
func (p *linePage) room() int {
	return p.from.home.book.Free() + len(p.from.of.Lines[p.i].Text)
}

// edited keeps every change at once. A line that was emptied gets its old text
// back, since there is a button for deleting it.
func (p *linePage) edited(text string) {
	p.text.Set(text)
	if strings.TrimSpace(text) == "" {
		text = p.before
	}
	p.from.home.book.Edit(p.from.of, p.i, text) // the field takes only what fits
	p.from.changed()
}

func (p *linePage) delete() {
	p.App().Pop()
	p.from.home.book.Delete(p.from.of, p.i)
	p.from.changed()
}
