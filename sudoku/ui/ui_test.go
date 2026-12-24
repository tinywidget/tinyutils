package ui

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/widgettest"

	"tinyutils/keep"
	"tinyutils/look"
	"tinyutils/sudoku/puzzle"
	"tinyutils/sudoku/solver"
)

var screens = []struct {
	name  string
	w, h  int
	sizes *tw.Sizes
}{{"480", 480, 800, &tw.Regular}, {"320", 320, 480, &tw.Compact}}

type bench struct {
	*widgettest.Screen
	t      *testing.T
	page   *Page
	app    *tw.App
	name   string
	answer solver.Grid
}

// start opens the app with nothing saved.
func start(t *testing.T, i int) *bench {
	keep.Use(&keep.Memory{})
	return restart(t, i)
}

func restart(t *testing.T, i int) *bench {
	s := screens[i]
	b := &bench{Screen: widgettest.NewScreen(s.w, s.h), t: t, page: New(), name: s.name}
	b.Density = s.sizes
	b.app = b.Start(b.page)
	b.app.SetTheme(&look.Light)
	b.step()
	b.solve()
	return b
}

func (b *bench) step() { b.Wait(1) }

func (b *bench) game() *puzzle.Game { return b.page.field.game }

// solve finds the answer from the clues.
func (b *bench) solve() {
	var g solver.Grid
	for i, c := range b.game().Cells {
		if c.Given {
			g[i] = c.Digit
		}
	}
	if n := solver.Solutions(g, 2, nil, &b.answer); n != 1 {
		b.t.Fatal(n, "solutions")
	}
}

func (b *bench) shot(name string) {
	b.step()
	if dir := os.Getenv("SHOTS"); dir != "" {
		if err := b.SavePNG(filepath.Join(dir, "sudoku-"+b.name+"-"+name+".png")); err != nil {
			b.t.Fatal(err)
		}
	}
}

func (b *bench) tap(cell int) { b.Tap(&b.page.field.cells[cell]) }
func (b *bench) key(k int)    { b.Tap(b.page.pad.find(k)) }

// empty returns the n-th empty cell.
func (b *bench) empty(n int) int {
	for i, c := range b.game().Cells {
		if c.Digit == 0 {
			if n == 0 {
				return i
			}
			n--
		}
	}
	b.t.Fatal("not so many empty cells")
	return 0
}

// finish solves the rest with taps.
func (b *bench) finish() {
	for i, c := range b.game().Cells {
		if c.Digit == 0 {
			b.tap(i)
			b.key(int(b.answer[i]))
		}
	}
	b.step()
}

func find[W tw.Widget](w tw.Widget) (found W) {
	if f, is := w.(W); is {
		return f
	}
	for i := range w.ChildCount() {
		if f := find[W](w.ChildAt(i)); tw.Widget(f) != tw.Widget(found) {
			return f
		}
	}
	return
}

// choose picks a level in the dialog, whose rows a test can't look into. They
// are above the button, which is at its bottom.
func (b *bench) choose(l puzzle.Level) {
	b.t.Helper()
	if b.game().CanUndo() {
		b.t.Fatal("the dialog has another line of text now")
	}
	if !b.app.CanPop() {
		b.Tap(&b.page.levelButton)
		b.step()
	}
	th := b.app.Theme()
	high := 14*th.Grid + th.Fonts[tw.TitleLarge].Height() + 10*th.Grid + 3*th.TileHeight + th.ButtonHeight
	top := (b.H-8*th.Grid-high)/2 + 7*th.Grid + th.Fonts[tw.TitleLarge].Height() + 5*th.Grid
	if b.H-8*th.Grid < high {
		b.t.Fatal("the dialog doesn't fit")
	}
	b.TapAt(b.W/2, top+int(l)*th.TileHeight+th.TileHeight/2)
	b.step()
	if b.app.CanPop() || b.game().Level != l || b.page.levelButton.Label != levels[l] {
		b.t.Fatal("didn't choose", levels[l])
	}
	b.solve()
}

func TestLevels(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		if b.game().Level != puzzle.Medium {
			t.Error("begins with", b.game().Level)
		}
		for l := range puzzle.Levels {
			b.Tap(&b.page.levelButton)
			b.shot("levels")
			b.choose(l)
			b.shot(levels[l])
		}
		// Everything is on the screen, and no key is too small.
		f := b.page.field
		for i := range f.cells {
			if !f.Bounds().Covers(f.cells[i].Bounds()) {
				t.Fatal("cell", i, "sticks out")
			}
		}
		p, least := b.page.pad, b.app.Theme().Px(58)
		if p.Bounds().Y1 > b.H || p.Bounds().Y0 < f.Bounds().Y1 {
			t.Error("the keys are at", p.Bounds())
		}
		for i := range p.keys {
			if s := p.keys[i].Size(); s.W < least || s.H < least {
				t.Errorf("%s: a key of %v", b.name, s)
			}
		}
		t.Logf("%s: cells of %v, keys of %v", b.name, f.cells[0].Size(), p.keys[0].Size())
	}
}

func TestPlay(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		g := b.game()
		b.key(5) // no cell yet
		at := b.empty(0)
		b.tap(at)
		if b.page.field.at != at || g.CanUndo() {
			t.Fatal("not picked")
		}
		d := int(b.answer[at])
		left := b.page.pad.find(d).left
		b.key(d)
		if int(g.Cells[at].Digit) != d || b.page.pad.find(d).left != left-1 || b.page.field.cells[at].face.wrong {
			t.Error("the digit isn't there")
		}
		b.key(erase)
		if g.Cells[at].Digit != 0 || !b.page.pad.find(erase).off {
			t.Error("not erased")
		}
		b.key(undo)
		b.key(undo)
		if g.Cells[at].Digit != 0 || g.CanUndo() || !b.page.pad.find(undo).off {
			t.Error("not undone")
		}

		// A mistake: a digit that is in the same row already.
		clue := at / 9 * 9
		for !g.Cells[clue].Given {
			clue++
		}
		bad := int(g.Cells[clue].Digit)
		b.key(bad)
		if !b.page.field.cells[at].face.wrong || !b.page.field.cells[clue].face.wrong {
			t.Error("no conflict shown")
		}

		// A clue can't be changed.
		b.tap(clue)
		b.key(bad%9 + 1)
		if int(g.Cells[clue].Digit) != bad {
			t.Error("changed a clue")
		}

		// Notes, and right digits.
		for n := range 6 {
			i := b.empty(n)
			if n%2 == 0 {
				b.tap(i)
				b.key(int(b.answer[i]))
			}
		}
		b.key(notes)
		for n := range 12 {
			b.tap(b.empty(n * 2))
			for d := 1; d <= 9; d++ {
				if n == 0 || (n+d)%3 == 0 {
					b.key(d)
				}
			}
		}
		if b.game().Cells[b.empty(0)].Notes != 1<<9-1 {
			t.Error("not all notes are there")
		}
		b.shot("light")
		b.Tap(find[*look.ThemeButton](b.page))
		b.shot("dark")
		b.key(notes)
		b.tap(clue)
		b.shot("dark-digit")
	}
}

// TestEveryPixel touches the whole puzzle: the cell is always the one that is
// there, also at its edges.
func TestEveryPixel(t *testing.T) {
	b := start(t, 1)
	f := b.page.field
	for y := range f.Size().H {
		for x := range f.Size().W {
			f.at = -1
			f.Pointer(tw.PointerEvent{Kind: tw.PointerDown, X: x, Y: y})
			for i := range f.cells {
				at := f.cells[i].Bounds()
				px, py := f.Bounds().X0+x, f.Bounds().Y0+y
				if px >= at.X0 && px < at.X1 && py >= at.Y0 && py < at.Y1 && f.at != i {
					t.Fatalf("%d, %d is in cell %d, not %d", x, y, i, f.at)
				}
			}
		}
	}
}

func TestSolved(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		b.choose(puzzle.Easy)
		b.Wait(70 * time.Second)
		b.finish()
		p := b.page
		if !p.over.Get() || p.message.Get() != "Solved in "+p.clock.Get()+".\nBest time!" {
			t.Fatal("not solved:", p.message.Get())
		}
		if p.best[puzzle.Easy] < 70 || p.best[puzzle.Easy] > 75 || p.best[puzzle.Medium] != 0 {
			t.Error("best times", p.best)
		}
		b.shot("solved")
		was := p.clock.Get()
		b.Wait(5 * time.Second)
		b.tap(3)
		b.page.Type('5')
		if p.clock.Get() != was || p.field.at != -1 || !b.game().Solved() {
			t.Error("it goes on")
		}
		// It is still there after a restart, and the best time too.
		keep.Flush()
		b = restart(t, i)
		p = b.page
		if !p.over.Get() || p.message.Get() != "Solved in "+was+"." || p.best[puzzle.Easy] < 70 {
			t.Error("after a restart:", p.message.Get(), p.best)
		}
		// Slower isn't better.
		best := p.best
		b.Tap(find[*tw.FilledButton](p))
		b.shot("levels-best")
		b.choose(puzzle.Easy)
		b.Wait(200 * time.Second)
		b.finish()
		if p.best != best || p.message.Get() != "Solved in "+p.clock.Get()+"." {
			t.Error(p.best, p.message.Get())
		}
	}
}

func TestClock(t *testing.T) {
	for s, want := range map[int]string{0: "0:00", 75: "1:15", 3599: "59:59", 3600: "1:00:00", 7505: "2:05:05"} {
		if got := clock(s); got != want {
			t.Error(s, got)
		}
	}
	keep.Use(&keep.Memory{})
	s := widgettest.NewScreen(480, 800)
	page := New()
	app := s.Start(&tw.Scaffold{})
	app.Push(page)
	s.Wait(10 * time.Second)
	if got := page.clock.Get(); got != "0:09" && got != "0:10" {
		t.Error("after 10 seconds:", got)
	}
	s.Wait(500 * time.Millisecond)
	page.Pause()
	was := page.clock.Get()
	s.Wait(time.Minute)
	page.Resume()
	app.Pop() // closed
	s.Wait(time.Minute)
	app.Push(page)
	s.Wait(16 * time.Millisecond)
	if page.clock.Get() != was {
		t.Error("went on from", was, "to", page.clock.Get())
	}
	s.Wait(10 * time.Second)
	if got := page.clock.Get(); got != "0:20" && got != "0:21" {
		t.Error("after 20 seconds:", got)
	}
}

// TestRestart is a power cut.
func TestRestart(t *testing.T) {
	b := start(t, 0)
	b.choose(puzzle.Hard)
	b.Wait(100 * time.Second)
	b.key(notes)
	for n := range 5 {
		b.tap(b.empty(n))
		b.key(n + 1)
	}
	b.key(notes)
	b.tap(b.empty(0))
	b.key(4)
	want, seconds := *b.game(), b.page.seconds
	keep.Flush()

	b = restart(t, 1)
	if *b.game() != want || b.page.levelButton.Label != "Hard" || b.page.seconds < seconds-1 || b.page.seconds > seconds+1 {
		t.Error("another game after a restart:", b.page.clock.Get())
	}
	b.key(undo)
	if b.game().Cells[b.empty(0)].Notes != 1 {
		t.Error("undo after a restart")
	}

	// The clock alone, and a page that is only looked at, save nothing.
	m := &keep.Memory{}
	keep.Use(m)
	b = restart(t, 1)
	b.tap(4)
	b.Wait(time.Minute)
	keep.Tick(time.Now())
	keep.Tick(time.Now().Add(time.Hour))
	if m.Erased != 0 {
		t.Error("saved without a change")
	}
}

func TestDamaged(t *testing.T) {
	b := start(t, 0)
	b.tap(b.empty(3))
	b.key(4)
	b.page.best[0] = 77
	good := append([]byte(nil), b.page.encode()...)
	if headSize+puzzle.MaxSize > keep.Max {
		t.Error("too long to be saved")
	}
	other := append([]byte(nil), good...)
	other[0]++
	bad := append([]byte(nil), good...)
	bad[headSize+1] = 0xFF
	for i, v := range [][]byte{{}, {version}, other, bad, good[:len(good)-1], good[:headSize], make([]byte, keep.Max)} {
		keep.Use(&keep.Memory{})
		if err := keep.Save(keep.Sudoku, v); err != nil {
			t.Fatal(err)
		}
		if b := restart(t, 0); b.page.best[0] != 0 || b.game().CanUndo() {
			t.Error("took damaged data", i)
		}
	}
	// Times that can't be: no panic, and something to read.
	for i := 1; i < headSize; i++ {
		good[i] = 0xFF
	}
	keep.Use(&keep.Memory{})
	keep.Save(keep.Sudoku, good)
	b = restart(t, 1)
	b.shot("long-time")
}

func TestTyping(t *testing.T) {
	b := start(t, 0)
	p := b.page
	for _, c := range []struct {
		r  rune
		at int
	}{{'d', 41}, {'s', 50}, {'a', 49}, {'w', 40}} {
		p.Type(c.r)
		if p.field.at != c.at {
			t.Errorf("%c: at %d", c.r, p.field.at)
		}
	}
	at := b.empty(0)
	b.tap(at)
	p.Type('7')
	if b.game().Cells[at].Digit != 7 {
		t.Error("no 7")
	}
	p.Type('\b')
	p.Type('n')
	p.Type('3')
	if b.game().Cells[at].Notes != 1<<2 {
		t.Error("no note")
	}
	p.Type('u')
	if b.game().Cells[at].Notes != 0 {
		t.Error("not undone")
	}
}

func TestFewPixelsAndMemory(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		b.step()
		b.page.Pause()
		b.step()
		shown := b.Shown
		if n := testing.AllocsPerRun(100, b.step); n != 0 || b.Shown != shown {
			t.Errorf("idle: %v allocations a frame, %d frames drawn", n, b.Shown-shown)
		}
		b.page.Resume()
		b.Wait(2 * time.Second)
		if n := testing.AllocsPerRun(20, b.step); n != 0 { // between two seconds
			t.Errorf("%v allocations a frame while the clock goes", n)
		}
		b.page.Pause()
		b.step()

		// Picking cells and pressing keys needs none either.
		cell, k := b.page.field.cells[b.empty(1)].Bounds(), b.page.pad.find(3).Bounds()
		press := func() {
			b.TapAt(cell.X0+3, cell.Y0+3)
			b.TapAt(k.X0+9, k.Y0+9)
			b.TapAt(5, cell.Y0+3)
			b.TapAt(cell.X0+3, cell.Y0+3)
			b.TapAt(k.X0+9, k.Y0+9)
		}
		press()
		if n := testing.AllocsPerRun(20, press); n != 0 {
			t.Errorf("%v allocations for a few taps", n)
		}
		before, frames := b.app.Stats.Pixels, b.Shown
		b.tap(0)
		b.step()
		b.tap(80)
		b.step()
		t.Logf("%s: %d pixels to pick a cell, in %d frames", b.name, (b.app.Stats.Pixels-before)/2, (b.Shown-frames)/2)
	}
}
