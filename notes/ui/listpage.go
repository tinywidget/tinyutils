package ui

import (
	"strconv"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"

	"tinyutils/notes/list"
)

// listPage shows one list.
type listPage struct {
	tw.Scaffold
	home *Page
	of   *list.List
	bar  tw.AppBar
	list tw.ListView
	add  input
	line *linePage // the line above it, or nil

	empty *tw.Value[bool]
	meter meter
}

func newListPage(home *Page, l *list.List) *listPage {
	p := &listPage{home: home, of: l, empty: tw.NewValue(false)}
	p.bar.Title = l.Title
	p.bar.Actions = []tw.Widget{&tw.IconButton{Icon: moreIcon, OnPressed: p.menu}}
	p.list.ItemBuilder, p.list.Separated = p.row, true
	p.add.room, p.add.longest, p.add.meter = home.book.RoomForLine, maxLine, &p.meter
	p.add.prepare("Add a line", "")
	p.add.OnSubmitted = p.submit
	p.refresh()
	p.AppBar = &p.bar
	p.Body = &tw.Builder{Builder: p.build}
	return p
}

func (p *listPage) build(t *tw.Theme) tw.Widget {
	return &tw.Column{
		CrossAxisAlignment: tw.CrossAxisStretch,
		Children: []tw.Widget{
			&tw.Expanded{Child: &tw.Stack{Children: []tw.Widget{
				&p.list,
				&tw.Center{Child: &tw.Visibility{Visible: p.empty, Child: &tw.Text{Data: "Nothing in it yet", Style: tw.LabelLarge}}},
			}}},
			&tw.Padding{Padding: tw.Symmetric(t.Px(20), 0), Child: &p.meter},
			p.home.undoBar(t),
			&tw.Padding{Padding: tw.All(t.Px(8)), Child: &p.add},
		},
	}
}

// Unmount runs when the page has gone. What was typed but not entered becomes
// a line, instead of getting lost.
func (p *listPage) Unmount() {
	p.home.open = nil
	if p.home.book.Add(p.of, p.add.Controller.Text()) == nil {
		p.home.changed()
	}
}

func (p *listPage) refresh() {
	p.list.ItemCount = len(p.of.Lines)
	p.list.Refresh()
	p.empty.Set(len(p.of.Lines) == 0)
	p.add.limit()
}

func (p *listPage) changed() {
	p.home.changed()
	p.refresh()
}

// submit adds the line that was typed, and gets ready for the next one.
func (p *listPage) submit(text string) {
	switch p.home.book.Add(p.of, text) {
	case nil:
		p.add.Controller.SetText("")
		p.changed()
		p.list.ScrollTo(len(p.of.Lines) * p.Theme().TileHeight)
	case list.ErrEmpty: // Enter without a text puts the keyboard away
		p.add.Controller.SetText("")
		return
	}
	// If it was refused, it stays in the field, and the meter says why.
	p.add.Focus()
}

// tick is called after a tap on a box. Only that row looks different.
func (p *listPage) tick(i int, done bool) {
	p.home.book.Tick(p.of, i, done)
	p.home.changed()
}

func (p *listPage) edit(i int) {
	p.line = newLinePage(p, i)
	p.App().Push(p.line)
}

// menu has what is needed less often.
func (p *listPage) menu() {
	app := p.App()
	tile := func(title, subtitle string, do func()) tw.Widget {
		return &tw.ListTile{Title: title, Subtitle: subtitle, OnTap: func() {
			app.Pop()
			do()
		}}
	}
	rows := &tw.Column{MainAxisSize: tw.MainAxisMin, CrossAxisAlignment: tw.CrossAxisStretch}
	rows.Children = append(rows.Children, tile("Rename", "", p.rename))
	if done := len(p.of.Lines) - p.of.Open(); done > 0 {
		rows.Children = append(rows.Children, tile("Delete ticked lines", strconv.Itoa(done)+" of "+strconv.Itoa(len(p.of.Lines)), p.deleteDone))
	}
	rows.Children = append(rows.Children, tile("Delete list", "", p.deleteList))
	app.ShowDialog(&tw.AlertDialog{Title: p.of.Title, Content: rows,
		Actions: []tw.Widget{&tw.TextButton{Label: "Cancel", OnPressed: app.Pop}}})
}

func (p *listPage) rename() {
	book := p.home.book
	room := func() int { return book.Free() + len(p.of.Title) }
	p.home.askName("Rename", "Rename", p.of.Title, room, func(name string) error {
		err := book.Rename(p.of, name)
		if err == nil {
			p.App().Pop()
			p.bar.Title = p.of.Title
			p.bar.MarkPaint()
			p.changed()
		}
		return err
	})
}

func (p *listPage) deleteDone() {
	p.home.book.DeleteDone(p.of)
	p.changed()
}

func (p *listPage) deleteList() {
	p.add.Controller.SetText("")
	p.home.book.DeleteList(p.of)
	p.home.changed()
	p.App().Pop()
}

func (p *listPage) row(i int, old tw.Widget) tw.Widget {
	r, _ := old.(*row)
	if r == nil {
		r = &row{page: p}
		r.box.Value = tw.NewValue(false)
		r.box.OnChanged = func(done bool) {
			p.tick(r.i, done)
			r.words.line.Done = done
			r.words.MarkPaint()
		}
		r.words.onTap = func() { p.edit(r.i) }
	}
	r.i, r.words.line = i, p.of.Lines[i]
	r.box.Value.Set(r.words.line.Done)
	return r
}

// row is a line of the list: a box to tick it off, and the text, which opens
// the line.
type row struct {
	tw.Node
	page  *listPage
	i     int
	box   tw.Checkbox
	words words
}

func (r *row) ChildCount() int { return 2 }

func (r *row) ChildAt(i int) tw.Widget {
	if i == 0 {
		return &r.box
	}
	return &r.words
}

func (r *row) Layout(c tw.Constraints) tw.Size {
	s := tw.Size{W: c.MaxW, H: c.MaxH}
	box, left := tw.LayoutChild(&r.box, c.Loose()), r.Theme().Px(8)
	tw.PlaceChild(&r.box, left, (s.H-box.H)/2)
	tw.LayoutChild(&r.words, tw.Tight(s.W-left-box.W, s.H))
	tw.PlaceChild(&r.words, left+box.W, 0)
	return s
}

// words is the text of a line. It gets two rows, and ends in "…" if that isn't
// enough. If the line is done, it is crossed out.
type words struct {
	tw.Node
	line    list.Line
	pressed bool
	onTap   func()
}

func (w *words) Layout(c tw.Constraints) tw.Size { return tw.Size{W: c.MaxW, H: c.MaxH} }

func (w *words) Pointer(e tw.PointerEvent) {
	s, was := w.Size(), w.pressed
	on := e.X >= 0 && e.X < s.W && e.Y >= 0 && e.Y < s.H
	w.pressed = on && (e.Kind == tw.PointerDown || e.Kind == tw.PointerMove && was)
	if w.pressed != was {
		w.MarkPaint()
	}
	if was && on && e.Kind == tw.PointerUp {
		w.onTap()
	}
}

func (w *words) Paint(c *paint.Canvas) {
	t, s := w.Theme(), w.Size()
	col := &t.Colors
	if w.pressed {
		c.Fill(paint.XYWH(0, 0, s.W, s.H), col.SurfacePressed)
	}
	front := col.OnSurface
	if w.line.Done {
		front = col.OnSurfaceVariant
	}
	f, x, wide := t.Fonts[tw.BodyMedium], t.Px(8), s.W-t.Px(28)
	first, rest := f.Line(w.line.Text, wide)
	if rest == "" {
		w.draw(c, f, x, (s.H-f.Height())/2, first, front)
		return
	}
	y := s.H/2 - f.Height()
	w.draw(c, f, x, y, first, front)
	y += f.Height()
	second, more := f.Line(rest, wide)
	if more != "" {
		second = f.Fit(rest, wide-f.Width("…"))
		c.Text(f, x+f.Width(second), y, "…", front)
	}
	w.draw(c, f, x, y, second, front)
}

func (w *words) draw(c *paint.Canvas, f *paint.Font, x, y int, s string, front paint.Color) {
	end := c.Text(f, x, y, s, front)
	if w.line.Done {
		thick := w.Theme().Px(2)
		c.Fill(paint.XYWH(x, y+f.Ascent()*2/3, end-x, thick), front)
	}
}
