package keep

import (
	"bytes"
	"errors"
	"hash/crc32"
	"strings"
	"testing"
	"time"
)

func TestSaveAndLoad(t *testing.T) {
	for name, f := range map[string]Flash{"memory": &Memory{}, "folder": Folder(t.TempDir())} {
		Use(f)
		if v := Load(Notes); v != nil {
			t.Error(name, "from nowhere:", v)
		}
		for _, v := range []string{"one", "", "three", strings.Repeat("x", Max), "\xff\xff\xff\xff"} {
			if err := Save(Notes, []byte(v)); err != nil {
				t.Fatal(name, err)
			}
			if err := Save(Alarms, []byte("other "+v[:min(len(v), 9)])); err != nil {
				t.Fatal(name, err)
			}
			if got := Load(Notes); string(got) != v || got == nil {
				t.Errorf("%s: %.20q, want %.20q", name, got, v)
			}
		}
		if err := Save(Notes, make([]byte, Max+1)); err == nil {
			t.Error(name, "saved too much")
		}
		if buf != [sectorSize]byte{} {
			t.Error(name, "something is left in the buffer")
		}
	}
}

// TestPowerCut ends a save after each step and each number of bytes.
func TestPowerCut(t *testing.T) {
	for cut := 0; cut < 40; cut++ {
		m := &Memory{}
		Use(m)
		Save(Sudoku, []byte("first"))
		Save(Sudoku, []byte("second"))
		flash = &dying{Memory: m, left: cut}
		Save(Sudoku, []byte("third"))
		flash = m
		got := string(Load(Sudoku))
		if got != "second" && got != "third" {
			t.Fatalf("after %d bytes: %q", cut, got)
		}
		if err := Save(Sudoku, []byte("fourth")); err != nil || string(Load(Sudoku)) != "fourth" {
			t.Fatalf("after %d bytes, saving again: %v", cut, err)
		}
	}
	// The very first save.
	m := &Memory{}
	flash = &dying{Memory: m, left: 7}
	Save(Sudoku, []byte("first"))
	flash = m
	if err := Save(Sudoku, []byte("again")); err != nil || string(Load(Sudoku)) != "again" {
		t.Error("after a cut first save:", err)
	}
}

type dying struct {
	*Memory
	left int
}

func (d *dying) Write(sector int, p []byte) error {
	d.Memory.Write(sector, bytes.Clone(p[:min(d.left&^3, len(p))]))
	return errors.New("no power")
}

func TestForeign(t *testing.T) {
	m := &Memory{}
	Use(m)
	m.Write(2*int(Notes), []byte("someone else's data."))
	if err := Save(Notes, []byte("x")); !errors.Is(err, ErrForeign) || m.Erased != 0 {
		t.Error("overwritten:", err)
	}
	if Load(Notes) != nil {
		t.Error("loaded")
	}
	if err := Save(Sudoku, []byte("x")); err != nil {
		t.Error("another slot:", err)
	}
}

func TestNothingLeftOfSettings(t *testing.T) {
	m := &Memory{}
	Use(m)
	Save(Settings, []byte("secret password"))
	Save(Settings, []byte("forgotten"))
	for _, s := range m.data {
		if bytes.Contains(s, []byte("secret")) {
			t.Error("the password is still there")
		}
	}
}

func TestLater(t *testing.T) {
	m := &Memory{}
	Use(m)
	now := time.Unix(0, 0)
	saves := 0
	v := func() []byte { saves++; return []byte("v") }
	for range 200 { // changes all the time
		Later(Notes, v)
		now = now.Add(16 * time.Millisecond)
		Tick(now)
	}
	if saves != 0 {
		t.Error("saved in the middle")
	}
	Later(Sudoku, v)
	for range 200 {
		now = now.Add(16 * time.Millisecond)
		Tick(now)
	}
	if saves != 2 || string(Load(Notes)) != "v" || string(Load(Sudoku)) != "v" {
		t.Error("saved", saves)
	}
	before := m.Erased
	Save(Notes, []byte("v"))
	if m.Erased != before {
		t.Error("the same value was written again")
	}
	Later(Notes, func() []byte { return []byte("w") })
	Flush()
	if string(Load(Notes)) != "w" {
		t.Error("not flushed")
	}
}

func TestChecksum(t *testing.T) {
	for _, s := range []string{"", "a", "123456789", strings.Repeat("\xff\x00x", 100)} {
		if got, want := checksum([]byte(s)), crc32.ChecksumIEEE([]byte(s)); got != want {
			t.Errorf("%.9q: %x, not %x", s, got, want)
		}
	}
}

// heldFlash notes what changes the flash without Hold.
type heldFlash struct {
	Memory
	held    bool
	changes int
	t       *testing.T
}

func (f *heldFlash) change() {
	f.t.Helper()
	f.changes++
	if !f.held {
		f.t.Error("the display isn't held")
	}
}

func (f *heldFlash) Erase(n int) error           { f.change(); return f.Memory.Erase(n) }
func (f *heldFlash) Write(n int, p []byte) error { f.change(); return f.Memory.Write(n, p) }

// TestHold checks that the display is held while the flash stops everything.
func TestHold(t *testing.T) {
	f := &heldFlash{t: t}
	old := Hold
	defer func() { Hold = old; Use(&Memory{}) }()
	Hold = func(do func()) { f.held = true; do(); f.held = false }
	Use(f)
	for _, s := range []Slot{Solitaire, Settings} {
		for _, v := range []string{"one", "two"} {
			if err := Save(s, []byte(v)); err != nil || string(Load(s)) != v {
				t.Error(s, v, err)
			}
		}
	}
	if f.changes != 9 { // two each, and Settings erases the old one
		t.Error(f.changes, "changes")
	}
}
