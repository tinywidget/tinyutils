package list

import (
	"reflect"
	"strings"
	"testing"
)

const max = 4080

// check compares what the book thinks it needs with what it does, and saves
// and loads it.
func check(t *testing.T, k *Book) {
	t.Helper()
	b := k.Save()
	if len(b) != k.size || k.Free() != k.max-len(b) || len(b) > k.max {
		t.Fatalf("%d bytes saved, %d counted, %d allowed", len(b), k.size, k.max)
	}
	if &b[0] != &k.buf[:1][0] {
		t.Error("Save took new memory")
	}
	again := Load(b, k.max)
	if len(again.Lists) != len(k.Lists) || again.size != k.size {
		t.Fatal("loaded another book")
	}
	for i, l := range k.Lists {
		m := again.Lists[i]
		if m.Title != l.Title || len(m.Lines) != len(l.Lines) || len(l.Lines) > 0 && !reflect.DeepEqual(m.Lines, l.Lines) {
			t.Fatal("loaded", m, "instead of", l)
		}
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func filled(t *testing.T) (*Book, *List) {
	k := Load(nil, max)
	check(t, k)
	l, err := k.AddList(" Shopping ")
	must(t, err)
	for _, s := range []string{"Milk", "Eggs ", "Crème fraîche", "Bread"} {
		must(t, k.Add(l, s))
	}
	k.Tick(l, 0, true)
	k.Tick(l, 2, true)
	return k, l
}

func text(l *List) string {
	s := l.Title + ":"
	for _, line := range l.Lines {
		s += " " + line.Text
		if line.Done {
			s += "+"
		}
	}
	return s
}

func want(t *testing.T, k *Book, l *List, s string) {
	t.Helper()
	if text(l) != s {
		t.Errorf("%q, want %q", text(l), s)
	}
	check(t, k)
}

func TestChanges(t *testing.T) {
	k, l := filled(t)
	want(t, k, l, "Shopping: Milk+ Eggs Crème fraîche+ Bread")
	if l.Open() != 2 {
		t.Error(l.Open(), "open")
	}
	must(t, k.Edit(l, 1, "6 eggs"))
	must(t, k.Rename(l, "Food"))
	want(t, k, l, "Food: Milk+ 6 eggs Crème fraîche+ Bread")

	k.DeleteDone(l)
	want(t, k, l, "Food: 6 eggs Bread")
	if k.CanUndo() == "" {
		t.Error("can't undo")
	}
	k.Undo()
	want(t, k, l, "Food: Milk+ 6 eggs Crème fraîche+ Bread")
	k.Undo() // does nothing now
	k.Delete(l, 3)
	want(t, k, l, "Food: Milk+ 6 eggs Crème fraîche+")
	must(t, k.Add(l, "Jam"))
	if k.CanUndo() != "" {
		t.Error("undo is still there after a change")
	}
	k.Undo()
	want(t, k, l, "Food: Milk+ 6 eggs Crème fraîche+ Jam")

	for _, title := range []string{"Second", "Third"} {
		_, err := k.AddList(title)
		must(t, err)
	}
	k.DeleteList(k.Lists[1])
	if len(k.Lists) != 2 || k.Lists[1].Title != "Third" {
		t.Error("deleted another one")
	}
	check(t, k)
	k.Undo()
	if len(k.Lists) != 3 || k.Lists[1].Title != "Second" || k.Lists[2].Title != "Third" {
		t.Error("not where it was")
	}
	check(t, k)

	k.DeleteList(k.Lists[1])
	k.DeleteDone(l)
	k.DeleteDone(l) // nothing to do, so the last undo stays
	k.Undo()
	want(t, k, l, "Food: Milk+ 6 eggs Crème fraîche+ Jam")
}

func TestRefused(t *testing.T) {
	k, l := filled(t)
	before, undo := text(l), k.CanUndo()
	if _, err := k.AddList("  "); err != ErrEmpty {
		t.Error(err)
	}
	if _, err := k.AddList(strings.Repeat("x", 256)); err != ErrLong {
		t.Error(err)
	}
	if err := k.Edit(l, 0, ""); err != ErrEmpty {
		t.Error(err)
	}
	if err := k.Add(l, strings.Repeat("x", 5000)); err != ErrFull {
		t.Error(err)
	}
	if text(l) != before || k.CanUndo() != undo {
		t.Error("changed anyway")
	}
	check(t, k)
}

// TestFull fills the memory to the last byte.
func TestFull(t *testing.T) {
	k, l := filled(t)
	must(t, k.Add(l, strings.Repeat("é", 1000)))
	must(t, k.Add(l, strings.Repeat("x", k.RoomForLine())))
	if k.Free() != 0 {
		t.Error(k.Free(), "bytes free")
	}
	check(t, k)
	if err := k.Add(l, "x"); err != ErrFull {
		t.Error(err)
	}
	if err := k.Edit(l, 0, "Milk!"); err != ErrFull {
		t.Error(err)
	}
	if err := k.Rename(l, "Shopping."); err != ErrFull {
		t.Error(err)
	}
	if _, err := k.AddList("x"); err != ErrFull {
		t.Error(err)
	}
	// What makes it no bigger still works.
	must(t, k.Edit(l, 0, "Tea"))
	k.Tick(l, 1, true)
	check(t, k)
	k.DeleteList(l)
	if k.Free() != max-1 {
		t.Error(k.Free())
	}
	k.Undo()
	check(t, k)
}

func TestDamaged(t *testing.T) {
	k, _ := filled(t)
	b := append([]byte(nil), k.Save()...)
	for n := range len(b) {
		// Half of a book is not a book.
		if d := Load(b[:n], max); len(d.Lists) != 0 {
			t.Error("loaded", n, "bytes")
		}
	}
	for i := range b {
		for x := range 256 {
			bad := append([]byte(nil), b...)
			bad[i] = byte(x)
			check(t, Load(bad, max))
		}
	}
	if d := Load(make([]byte, max+1), max); len(d.Lists) != 0 {
		t.Error("loaded too much")
	}
}

func FuzzLoad(f *testing.F) {
	k := Load(nil, max)
	l, _ := k.AddList("Shopping")
	k.Add(l, "Milk")
	f.Add(append([]byte(nil), k.Save()...))
	f.Fuzz(func(t *testing.T, b []byte) { check(t, Load(b, max)) })
}
