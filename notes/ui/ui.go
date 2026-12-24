// Package ui has the pages of the notes app: all lists, one list and one line.
package ui

import (
	"strconv"

	tw "github.com/tinywidget/tinywidget"

	"tinyutils/keep"
	"tinyutils/look"
	"tinyutils/notes/list"
)

// Page is the first page, with all lists.
type Page struct {
	tw.Scaffold
	book *list.Book
	save func() []byte
	list tw.ListView
	open *listPage // the list above it, or nil

	empty  *tw.Value[bool]
	meter  meter
	create tw.FilledButton // for a new list
	// What Undo would bring back, for the bar on both pages.
	undoes  *tw.Value[string]
	canUndo *tw.Value[bool]
}

// New builds the app with the lists that were saved.
func New() *Page {
	p := &Page{
		book:   list.Load(keep.Load(keep.Notes), keep.Max),
		empty:  tw.NewValue(false),
		undoes: tw.NewValue(""), canUndo: tw.NewValue(false),
	}
	p.save = p.book.Save
	p.create.Label = "New list"
	p.list.ItemBuilder, p.list.Separated = p.row, true
	p.show()
	p.Body = &tw.Builder{Builder: p.build}
	return p
}

func (p *Page) build(t *tw.Theme) tw.Widget {
	return &tw.Column{
		CrossAxisAlignment: tw.CrossAxisStretch,
		Children: []tw.Widget{
			&tw.Padding{Padding: tw.All(t.Px(4)), Child: &tw.Row{Children: []tw.Widget{
				&look.BackButton{},
				&tw.SizedBox{Width: t.Px(8)},
				&tw.Icon{Icon: listIcon},
				&tw.SizedBox{Width: t.Px(12)},
				&tw.Expanded{Child: &tw.Text{Data: "Notes", Style: tw.TitleLarge}},
				&look.ThemeButton{},
			}}},
			&tw.Expanded{Child: &tw.Stack{Children: []tw.Widget{
				&p.list,
				&tw.Center{Child: &tw.Visibility{Visible: p.empty, Child: &tw.Text{Data: "No lists yet", Style: tw.LabelLarge}}},
			}}},
			&tw.Padding{Padding: tw.Symmetric(t.Px(20), 0), Child: &p.meter},
			p.undoBar(t),
			&tw.Padding{Padding: tw.All(t.Px(12)), Child: &p.create},
		},
	}
}

// undoBar is there after something was deleted, until the next change.
func (p *Page) undoBar(t *tw.Theme) tw.Widget {
	return &tw.Visibility{Visible: p.canUndo, Child: &tw.Padding{
		Padding: tw.EdgeInsets{Left: t.Px(20), Top: t.Px(4), Right: t.Px(12), Bottom: t.Px(4)},
		Child: &tw.Row{Children: []tw.Widget{
			&tw.Expanded{Child: &tw.Text{Value: p.undoes}},
			look.NewSoftButton("Undo", p.undo),
		}},
	}}
}

func (p *Page) undo() {
	p.book.Undo()
	p.changed()
	if p.open != nil {
		p.open.refresh()
	}
}

// changed saves the lists soon, and shows what is new about them.
func (p *Page) changed() {
	keep.Later(keep.Notes, p.save)
	p.show()
}

func (p *Page) show() {
	p.list.ItemCount = len(p.book.Lists)
	p.list.Refresh()
	p.empty.Set(len(p.book.Lists) == 0)
	p.meter.show(p.book.RoomForList(), false)
	p.allowNew(p.book.RoomForList() > 0)
	p.undoes.Set(p.book.CanUndo())
	p.canUndo.Set(p.book.CanUndo() != "")
}

// allowNew greys the button out while there is no room for another list. The
// line above it says why.
func (p *Page) allowNew(ok bool) {
	if ok == (p.create.OnPressed != nil) {
		return
	}
	p.create.OnPressed = nil
	if ok {
		p.create.OnPressed = p.newList
	}
	p.create.MarkPaint()
}

// listRow is a list on the first page.
type listRow struct {
	tw.ListTile
	i int
}

func (p *Page) row(i int, old tw.Widget) tw.Widget {
	r, _ := old.(*listRow)
	if r == nil {
		r = &listRow{}
		r.OnTap = func() { p.openList(p.book.Lists[r.i]) }
	}
	l := p.book.Lists[i]
	r.i, r.Title, r.Subtitle = i, l.Title, state(l)
	return r
}

// state is how many lines of a list are open and done.
func state(l *list.List) string {
	open := l.Open()
	done := len(l.Lines) - open
	switch {
	case len(l.Lines) == 0:
		return "Empty"
	case open == 0:
		return "All done"
	case done == 0:
		return strconv.Itoa(open) + " open"
	}
	return strconv.Itoa(open) + " open, " + strconv.Itoa(done) + " done"
}

// openList opens a list.
func (p *Page) openList(l *list.List) *listPage {
	p.open = newListPage(p, l)
	p.App().Push(p.open)
	return p.open
}

func (p *Page) newList() {
	app := p.App()
	p.askName("New list", "Create", "", p.book.RoomForList, func(name string) error {
		l, err := p.book.AddList(name)
		if err == nil {
			app.Pop()
			p.changed()
			p.list.ScrollTo(len(p.book.Lists) * p.Theme().TileHeight)
			p.openList(l).add.Focus()
		}
		return err
	})
}

// askName shows a dialog for the name of a list. do uses it and closes the
// dialog, unless it returns an error.
func (p *Page) askName(title, action, name string, room func() int, do func(name string) error) {
	app := p.App()
	problem := tw.NewValue("")
	m := &meter{}
	f := &input{room: room, longest: maxName, meter: m}
	f.prepare("Name", name)
	f.Error = problem
	f.changed = func(string) { problem.Set("") }
	f.OnSubmitted = func(name string) {
		if err := do(name); err != nil {
			problem.Set(explain(err))
			f.Focus()
		}
	}
	app.ShowDialog(&tw.AlertDialog{
		Title: title,
		Content: &tw.Column{
			MainAxisSize: tw.MainAxisMin, CrossAxisAlignment: tw.CrossAxisStretch,
			Children: []tw.Widget{f, m},
		},
		Actions: []tw.Widget{
			&tw.TextButton{Label: "Cancel", OnPressed: app.Pop},
			&tw.TextButton{Label: action, OnPressed: func() { f.OnSubmitted(f.Controller.Text()) }},
		},
	})
	f.Focus()
}

func explain(err error) string {
	if err == list.ErrEmpty {
		return "It needs a name"
	}
	return err.Error()
}
