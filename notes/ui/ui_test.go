package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/widgettest"

	"tinyutils/keep"
	"tinyutils/look"
	"tinyutils/notes/list"
)

// screens are the sizes of screen that the app is for.
var screens = []struct {
	name  string
	w, h  int
	sizes *tw.Sizes
}{{"480", 480, 800, &tw.Regular}, {"320", 320, 480, &tw.Compact}}

type bench struct {
	*widgettest.Screen
	t    *testing.T
	page *Page
	app  *tw.App
	name string
}

// start begins with empty memory.
func start(t *testing.T, i int) *bench {
	keep.Use(&keep.Memory{})
	return restart(t, i)
}

// restart begins with what was saved.
func restart(t *testing.T, i int) *bench {
	s := screens[i]
	b := &bench{Screen: widgettest.NewScreen(s.w, s.h), t: t, page: New(), name: s.name}
	b.Density = s.sizes
	b.app = b.Start(b.page)
	b.app.SetTheme(&look.Light)
	b.settle()
	return b
}

// settle waits until pages, lists and the keyboard have stopped moving.
func (b *bench) settle() { b.Wait(time.Second) }

// shot saves the screen as a picture if SHOTS names a folder.
func (b *bench) shot(name string) {
	b.settle()
	if dir := os.Getenv("SHOTS"); dir != "" {
		if err := b.SavePNG(filepath.Join(dir, "notes-"+b.name+"-"+name+".png")); err != nil {
			b.t.Fatal(err)
		}
	}
}

// find returns the widget in w for which ok is true.
func find(w tw.Widget, ok func(tw.Widget) bool) tw.Widget {
	if ok(w) {
		return w
	}
	for i := range w.ChildCount() {
		if f := find(w.ChildAt(i), ok); f != nil {
			return f
		}
	}
	return nil
}

func labelled(label string) func(tw.Widget) bool {
	return func(w tw.Widget) bool {
		switch w := w.(type) {
		case *tw.FilledButton:
			return w.Label == label
		case *look.SoftButton:
			return w.Label == label
		}
		return false
	}
}

func (b *bench) tap(w tw.Widget) {
	b.t.Helper()
	if w == nil {
		b.t.Fatal("nothing to tap")
	}
	b.Tap(w)
	b.settle()
}

// keys types with the keyboard on the screen, whose rows and widths are in the
// toolkit's keyboard.go. A capital is only possible where the keyboard turns
// to capitals by itself.
func (b *bench) keys(s string) {
	th := b.app.Theme()
	high := 4*th.KeyRowHeight + 2*th.Grid
	for _, r := range s {
		row, x := -1, 0
		switch r {
		case ' ':
			row, x = 3, 50
		case '.':
			row, x = 3, 80
		case '\n':
			row, x = 3, 92
		case '\b':
			row, x = 2, 92
		}
		for i, keys := range []string{"qwertyuiop", "asdfghjkl", "zxcvbnm"} {
			if at := strings.IndexRune(keys, unicode.ToLower(r)); at >= 0 {
				row, x = i, []int{5, 10, 20}[i]+10*at
			}
		}
		if row < 0 {
			b.t.Fatalf("no key %q", r)
		}
		b.TapAt(b.W*x/100, b.H-high+th.Grid+row*th.KeyRowHeight+th.KeyRowHeight/2)
	}
}

// menu taps a line of the menu, which a test can't look into. The dialog is in
// the middle, with a title above its lines and a button below them.
func (b *bench) menu(i, of int) {
	th := b.app.Theme()
	b.tap(b.page.open.bar.Actions[0])
	above := th.Fonts[tw.TitleLarge].Height() + 5*th.Grid
	below := th.ButtonHeight + 5*th.Grid
	middle := (b.H + above - below) / 2
	b.TapAt(b.W/2, middle+(2*i-of+1)*th.TileHeight/2)
	b.settle()
}

func (b *bench) row(i int) *row {
	b.t.Helper()
	r, _ := b.page.open.list.Item(i).(*row)
	if r == nil {
		b.t.Fatal("no row", i)
	}
	return r
}

func text(l *list.List) string {
	s := l.Title + ":"
	for _, line := range l.Lines {
		s += " " + line.Text
		if line.Done {
			s += "+"
		}
		s += ";"
	}
	return s
}

// want compares all lists, also with what is saved.
func (b *bench) want(lists ...string) {
	b.t.Helper()
	keep.Flush()
	for _, k := range []*list.Book{b.page.book, list.Load(keep.Load(keep.Notes), keep.Max)} {
		var got []string
		for _, l := range k.Lists {
			got = append(got, text(l))
		}
		if strings.Join(got, "|") != strings.Join(lists, "|") {
			b.t.Fatalf("%s: %q, want %q", b.name, got, lists)
		}
	}
}

func (b *bench) newList(name string) {
	b.t.Helper()
	b.tap(find(b.page, labelled("New list")))
	b.keys(name + "\n")
	b.settle()
	if b.page.open == nil {
		b.t.Fatal("no new list")
	}
}

func TestUse(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		b.shot("none")
		b.tap(find(b.page, labelled("New list")))
		b.keys("Shopping")
		b.shot("new")
		b.keys("\n")
		b.shot("empty")
		b.want("Shopping:")

		// One line after another, without touching anything but the keyboard.
		b.keys("Milk\nBread and butter\n  \b\bEggs\nTea")
		b.shot("typing")
		b.keys("\n\n") // the second one puts the keyboard away
		b.settle()
		b.want("Shopping: Milk; Bread and butter; Eggs; Tea;")

		b.tap(&b.row(1).box)
		b.tap(&b.row(3).box)
		b.want("Shopping: Milk; Bread and butter+; Eggs; Tea+;")
		b.shot("light")

		// Edit a line and make it long.
		b.tap(&b.row(2).words)
		if b.page.open.line == nil {
			t.Fatal("no page for the line")
		}
		b.tap(&b.page.open.line.field)
		b.app.Type(strings.Repeat(" from the farm shop, and if they have none, from the market", 3))
		b.shot("line-typing")
		b.keys("\n")
		b.settle()
		if b.page.open.line != nil {
			t.Fatal("still open")
		}
		long := "Eggs" + strings.Repeat(" from the farm shop, and if they have none, from the market", 3)
		b.want("Shopping: Milk; Bread and butter+; " + long + "; Tea+;")
		b.shot("long")
		b.tap(&b.row(2).words)
		b.shot("line")
		b.app.Pop()
		b.settle()

		// Delete one line, and bring it back.
		b.tap(&b.row(0).words)
		b.tap(b.page.open.line.AppBar.(*tw.AppBar).Actions[0])
		b.want("Shopping: Bread and butter+; " + long + "; Tea+;")
		b.shot("undo")
		b.tap(find(b.page.open, labelled("Undo")))
		b.want("Shopping: Milk; Bread and butter+; " + long + "; Tea+;")

		// The ticked ones.
		b.tap(b.page.open.bar.Actions[0])
		b.shot("menu")
		b.app.Pop()
		b.settle()
		b.menu(1, 3)
		b.want("Shopping: Milk; " + long + ";")

		b.menu(0, 2)
		b.keys("\b\b\b\bs\n")
		b.settle()
		b.want("Shops: Milk; " + long + ";")
		if b.page.open.bar.Title != "Shops" {
			t.Error(b.page.open.bar.Title)
		}
		b.app.Pop()
		b.settle()

		b.newList("Holiday")
		b.keys("Passport") // and back, without Enter
		b.app.Pop()
		b.settle()
		b.want("Shops: Milk; "+long+";", "Holiday: Passport;")

		b.Tap(find(b.page, func(w tw.Widget) bool { _, ok := w.(*look.ThemeButton); return ok }))
		b.shot("dark-lists")
		b.tap(b.page.list.Item(0))
		b.tap(&b.row(0).box)
		b.shot("dark")
		b.tap(&b.page.open.add)
		b.shot("dark-typing")
		b.keys("\n")
		b.settle()
		b.tap(&b.row(1).words)
		b.shot("dark-line")
		b.app.Pop()
		b.settle()
		b.tap(b.page.open.bar.Actions[0])
		b.shot("dark-menu")
		b.app.Pop()
		b.settle()
		b.menu(2, 3)
		b.want("Holiday: Passport;")
		if b.page.open != nil || b.app.CanPop() {
			t.Error("the deleted list is still open")
		}
		b.shot("dark-undo")
		b.tap(find(b.page, labelled("Undo")))
		b.want("Shops: Milk+; "+long+";", "Holiday: Passport;")
	}
}

func TestRestart(t *testing.T) {
	b := start(t, 0)
	b.newList("Shopping")
	b.keys("Milk\nEggs\n\n")
	b.settle()
	b.tap(&b.row(0).box)
	b.Wait(3 * time.Second)
	keep.Flush()

	b = restart(t, 1)
	b.want("Shopping: Milk+; Eggs;")
	if s := b.page.list.Item(0).(*listRow).Subtitle; s != "1 open, 1 done" {
		t.Error(s)
	}

	for _, bad := range [][]byte{{}, {9}, {1, 5}, {1, 0, 255, 255}, make([]byte, keep.Max)} {
		if err := keep.Save(keep.Notes, bad); err != nil {
			t.Fatal(err)
		}
		b := restart(t, 0)
		if len(b.page.book.Lists) != 0 {
			t.Error("loaded", bad)
		}
		b.newList("New")
		b.want("New:")
	}
}

// TestFull types until nothing more fits.
func TestFull(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		b.newList("Many")
		p := b.page.open
		line := strings.Repeat("abcdefgh ", 22) + "x" // 199 characters
		n := 0
		for b.page.book.Free() > 450 {
			for _, r := range line {
				b.app.Type(string(r))
			}
			b.app.Press(tw.KeyEnter)
			n++
		}
		if len(p.of.Lines) != n {
			t.Fatal(len(p.of.Lines), "lines of", n)
		}
		b.shot("tight")
		if !strings.HasPrefix(p.meter.Data, "Room for ") {
			t.Error(p.meter.Data)
		}
		for range 300 {
			b.app.Type("x")
		}
		b.shot("full")
		if p.meter.Data != full {
			t.Error(p.meter.Data)
		}
		typed := p.add.Controller.Text()
		if len(typed) < 100 {
			t.Error("only", len(typed), "characters")
		}
		b.app.Press(tw.KeyEnter)
		b.settle()
		if got := p.of.Lines[len(p.of.Lines)-1].Text; got != typed {
			t.Error("lost some of what was typed")
		}
		if free := b.page.book.Free(); free >= most+2 {
			t.Error(free, "bytes free")
		}

		// One more is refused, and stays in the field.
		b.app.Type("€")
		b.app.Press(tw.KeyEnter)
		b.settle()
		if len(p.of.Lines) != n+1 || p.add.Controller.Text() != "€" {
			t.Error(len(p.of.Lines), "lines,", p.add.Controller.Text())
		}
		p.add.Controller.SetText("")
		b.app.Press(tw.KeyEscape)
		b.settle()

		// Editing can't make it bigger either, only smaller.
		p.edit(n)
		b.settle()
		b.tap(&p.line.field)
		for range 20 {
			b.app.Type("é")
		}
		if got := p.of.Lines[n].Text; got != p.line.field.Controller.Text() {
			t.Error("the field has", p.line.field.Controller.Text(), "but the list", got)
		}
		b.shot("line-full")
		for range 50 {
			b.app.Press(tw.KeyBackspace)
		}
		b.app.Press(tw.KeyEnter)
		b.settle()
		if got := len(p.of.Lines[n].Text); got > len(typed)-40 {
			t.Error("not shorter:", got)
		}
		b.page.book.Add(p.of, strings.Repeat("x", b.page.book.RoomForLine()))
		b.app.Pop()
		b.settle()
		b.page.show()
		b.tap(find(b.page, labelled("New list")))
		if b.app.CanPop() {
			t.Error("asks for a name that has no room")
		}
		b.shot("lists-full")
		keep.Failed = func(err error) { t.Error(err) }
		keep.Flush()
		if v := keep.Load(keep.Notes); len(v) == 0 || len(v) > keep.Max {
			t.Error(len(v), "bytes saved")
		}
	}
}

// TestLongest stops at the longest line and the longest name.
func TestLongest(t *testing.T) {
	b := start(t, 1)
	b.tap(find(b.page, labelled("New list")))
	for range maxName + 9 {
		b.app.Type("W")
	}
	b.shot("longest-name")
	b.app.Press(tw.KeyEnter)
	b.settle()
	if n := len(b.page.open.of.Title); n != maxName {
		t.Error("a name of", n)
	}
	for range maxLine + 9 {
		b.app.Type("é")
	}
	b.shot("longest-line")
	b.app.Press(tw.KeyEnter)
	if n := len(b.page.open.of.Lines[0].Text); n != 2*maxLine {
		t.Error("a line of", n)
	}
	b.app.Press(tw.KeyEscape)
	b.settle()
	b.tap(b.page.open.bar.Actions[0])
	b.shot("longest-menu")
}

func TestNoName(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		b.tap(find(b.page, labelled("New list")))
		b.keys(" \n")
		b.shot("no-name")
		if !b.app.CanPop() || len(b.page.book.Lists) != 0 {
			t.Fatal("made a list without a name")
		}
		b.keys("a\n")
		b.settle()
		b.want("A:")
	}
}

// TestEmptied takes all of the text out of a line, which keeps the old one.
func TestEmptied(t *testing.T) {
	b := start(t, 0)
	b.newList("a")
	b.keys("Tea\n\n")
	b.settle()
	b.tap(&b.row(0).words)
	b.tap(&b.page.open.line.field)
	b.keys("\b\b\b\b")
	b.app.Pop()
	b.settle()
	b.want("A: Tea;")
}

// TestScroll has more lists and lines than fit.
func TestScroll(t *testing.T) {
	b := start(t, 1)
	for i := range 30 {
		l, err := b.page.book.AddList("List " + strings.Repeat("i", i))
		if err != nil {
			t.Fatal(err)
		}
		for range 10 {
			b.page.book.Add(l, "Line")
		}
	}
	b.page.changed()
	b.settle()
	drag := func() {
		b.X, b.Y, b.Down = 200, 300, true
		b.Wait(1)
		for b.Y > 110 {
			b.Y -= 10
			b.Wait(1)
		}
		b.Down = false
		b.settle()
	}
	drag()
	if b.page.list.Offset() < 100 || b.page.open != nil {
		t.Error("lists at", b.page.list.Offset())
	}
	b.page.list.ScrollTo(1 << 20)
	b.Wait(3 * time.Second)
	b.tap(b.page.list.Item(29))
	if b.page.open.of != b.page.book.Lists[29] {
		t.Error("opened another list")
	}
	drag()
	if b.page.open.list.Offset() < 50 || b.page.open.line != nil {
		t.Error("lines at", b.page.open.list.Offset())
	}
	b.tap(&b.page.open.add)
	b.keys("Last\n")
	b.settle()
	r := b.row(10)
	if at, field := b.app.OnScreen(r), b.app.OnScreen(&b.page.open.add); at.Y0 < 0 || at.Y1 > field.Y0 {
		t.Error("the new line is at", at, "and the field at", field)
	}
	b.shot("scrolled")
}

func TestTargets(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		b.newList("a")
		b.keys("b\n\n")
		b.settle()
		least := b.app.Theme().Px(58)
		targets := []tw.Widget{&b.row(0).box, &b.row(0).words, &b.page.open.add, b.page.open.bar.Actions[0]}
		b.app.Pop()
		b.settle()
		targets = append(targets, b.page.list.Item(0), find(b.page, labelled("New list")))
		for _, w := range targets {
			if s := w.Base().Size(); s.W < least || s.H < least {
				t.Errorf("%s: %T of %v", b.name, w, s)
			}
		}
	}
}

func TestFewPixelsAndMemory(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		idle := func(where string) {
			b.settle()
			shown := b.Shown
			if n := testing.AllocsPerRun(100, func() { b.Wait(1) }); n != 0 || b.Shown != shown {
				t.Errorf("%s, idle: %v allocations a frame, %d frames drawn", where, n, b.Shown-shown)
			}
		}
		idle("lists")
		b.newList("Shopping")
		b.keys("Milk\nEggs\n\n")
		idle("list")

		// A tick changes one row, in both framebuffers.
		before := b.app.Stats.Pixels
		b.Tap(&b.row(0).box)
		b.settle()
		r := b.row(0).Size()
		n := b.app.Stats.Pixels - before
		t.Logf("%s: %d pixels for a tick, of %d", b.name, n, b.W*b.H)
		if n > 8*r.W*r.H {
			t.Error("too many")
		}

		b.tap(&b.row(1).words)
		idle("line")
		b.app.Pop()
		b.settle()
		b.tap(&b.page.open.add)
		b.keys("Some")
		// Between two blinks of the cursor nothing may happen either.
		b.Wait(100 * time.Millisecond)
		if n := testing.AllocsPerRun(10, func() { b.Wait(1) }); n != 0 {
			t.Errorf("typing, idle: %v allocations a frame", n)
		}
		before = b.app.Stats.Pixels
		b.keys("w")
		n = b.app.Stats.Pixels - before
		t.Logf("%s: %d pixels for a key", b.name, n)
		if n > b.W*b.H/2 {
			t.Error("too many")
		}
	}
}
