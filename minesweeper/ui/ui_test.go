package ui

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/widgettest"

	"tinyutils/keep"
	"tinyutils/look"
	"tinyutils/minesweeper/mines"
)

var screens = []struct {
	name          string
	w, h          int
	sizes         *tw.Sizes
	columns, rows int // of the hardest level
}{
	{"480", 480, 800, &tw.Regular, 8, 10},
	{"320", 320, 480, &tw.Compact, 7, 8},
}

type bench struct {
	*widgettest.Screen
	t    *testing.T
	page *Page
	app  *tw.App
	name string
}

func start(t *testing.T, i int) *bench {
	s := screens[i]
	b := &bench{Screen: widgettest.NewScreen(s.w, s.h), t: t, page: New(), name: s.name}
	b.Density = s.sizes
	b.app = b.Start(b.page)
	b.app.SetTheme(&look.Light)
	b.step()
	return b
}

func (b *bench) step() { b.Wait(1) }

func (b *bench) game() *mines.Game { return b.page.field.game }

func (b *bench) tap(i int) { b.Tap(&b.page.field.cells[i]) }

// hold keeps a finger on a cell.
func (b *bench) hold(i int, d time.Duration) {
	at := b.page.field.cells[i].Bounds()
	b.X, b.Y, b.Down = (at.X0+at.X1)/2, (at.Y0+at.Y1)/2, true
	b.Wait(d)
	b.Down = false
	b.step()
}

// shot saves the screen as a picture if SHOTS names a folder.
func (b *bench) shot(name string) {
	b.step()
	if dir := os.Getenv("SHOTS"); dir != "" {
		if err := b.SavePNG(filepath.Join(dir, "mines-"+b.name+"-"+name+".png")); err != nil {
			b.t.Fatal(err)
		}
	}
}

// pick returns a cell for which ok is true.
func (b *bench) pick(ok func(c mines.Cell) bool) int {
	for i, c := range b.game().Cells {
		if ok(c) {
			return i
		}
	}
	b.t.Fatal("no such cell")
	return 0
}

func hidden(c mines.Cell) bool { return c.Mine && !c.Flag }
func safe(c mines.Cell) bool   { return !c.Mine && !c.Open }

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

// choose picks a level in the dialog.
func (b *bench) choose(name string) {
	var tiles []*tw.ListTile
	b.Tap(&b.page.levelButton)
	b.shot("levels")
	for i := range b.page.levels {
		tiles = append(tiles, b.page.levelTile(&b.page.levels[i]))
	}
	// The dialog is a page of its own, which a test can't look into. So go by
	// where its rows are: in the middle of the screen, below each other.
	h := b.app.Theme().TileHeight
	title := b.app.Theme().Fonts[tw.TitleLarge].Height() + 5*b.app.Theme().Grid
	below := b.app.Theme().ButtonHeight + 5*b.app.Theme().Grid
	middle := (b.H + title - below) / 2
	for i, l := range tiles {
		if l.Title == name {
			b.TapAt(b.W/2, middle+(i-1)*h)
		}
	}
	b.step()
	if b.app.CanPop() || b.page.level.name != name {
		b.t.Fatal("didn't choose", name)
	}
}

func TestLevels(t *testing.T) {
	for i, s := range screens {
		b := start(t, i)
		for less, name := range []string{"Hard", "Medium", "Easy"} {
			b.choose(name)
			g := b.game()
			if g.Columns != s.columns-less || g.Rows != s.rows-less {
				t.Errorf("%s, %s: %d x %d", s.name, name, g.Columns, g.Rows)
			}
			b.tap(g.Columns * g.Rows / 2)
			b.shot(name)
			// 7 mm, or nearly.
			if c, least := b.page.field.cells[0].Size(), b.app.Theme().Px(cellSize); c.W < least || c.H < least {
				t.Errorf("%s, %s: cells of %v", s.name, name, c)
			}
			f := b.page.field.Bounds()
			for j := range g.Cells {
				if !f.Covers(b.page.field.cells[j].Bounds()) {
					t.Fatal("cell", j, "sticks out")
				}
			}
		}
	}
}

func TestWin(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		p := b.page
		if p.clock.Get() != "0:00" || p.left.Get() == "0" {
			t.Error(p.clock.Get(), p.left.Get())
		}
		b.tap(20)
		if b.game().State == mines.Lost || b.game().Cells[20].Near != 0 {
			t.Fatal("the first tap opened no area")
		}
		// Flags, both ways.
		total := b.game().Left()
		b.hold(b.pick(hidden), 500*time.Millisecond)
		b.TapAt(b.W*6/10, b.H-b.app.Theme().Px(30))
		if p.mode.Chosen != 1 {
			t.Fatal("not flagging")
		}
		b.tap(b.pick(hidden))
		if b.game().Left() != total-2 {
			t.Error(b.game().Left(), "left of", total)
		}
		b.Wait(74 * time.Second)
		b.shot("light")
		b.TapAt(b.W*2/10, b.H-b.app.Theme().Px(30))
		for !b.game().Over() {
			b.tap(b.pick(safe))
		}
		if b.game().State != mines.Won || p.left.Get() != "0" || p.clock.Get()[:3] != "1:1" {
			t.Error(b.game().State, p.left.Get(), p.clock.Get())
		}
		if m := p.message.Get(); m != "You won in "+p.clock.Get()+".\nBest time!" {
			t.Error(m)
		}
		if best := p.level.best; best < 74 || best > 78 {
			t.Error("best time", best)
		}
		b.shot("won")

		// A slower game isn't the best.
		b.tapNewGame()
		if p.clock.Get() != "0:00" || b.game().State != mines.Ready {
			t.Error("not a new game")
		}
		b.tap(0)
		b.Wait(200 * time.Second)
		for !b.game().Over() {
			b.tap(b.pick(safe))
		}
		if best := p.level.best; best > 78 {
			t.Error("best time", best)
		}
		b.shot("won-again")
	}
}

// tapNewGame taps the big button that is there after a game.
func (b *bench) tapNewGame() {
	b.Tap(find(b.page, func(w tw.Widget) bool { _, ok := w.(*tw.FilledButton); return ok }))
	b.step()
}

func TestLose(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		b.choose("Hard")
		b.tap(30)
		b.hold(b.pick(safe), 500*time.Millisecond) // wrong
		b.hold(b.pick(hidden), 500*time.Millisecond)
		b.Tap(find(b.page, func(w tw.Widget) bool { _, ok := w.(*look.ThemeButton); return ok }))
		b.shot("dark")
		b.tap(b.pick(hidden))
		if b.game().State != mines.Lost || !b.page.over.Get() {
			t.Fatal("still alive")
		}
		b.shot("lost")
		clock := b.page.clock.Get()
		b.Wait(5 * time.Second)
		if b.page.clock.Get() != clock {
			t.Error("the clock goes on")
		}
		b.tapNewGame()
		b.shot("fresh")
		for i := range b.game().Cells {
			if b.page.field.cells[i].face != closed {
				t.Fatal("cell", i, "isn't closed")
			}
		}
	}
}

func TestOpenNeighbours(t *testing.T) {
	b := start(t, 0)
	b.tap(20)
	g := b.game()
	for i := range g.Cells {
		if g.Cells[i].Mine {
			b.hold(i, 500*time.Millisecond)
		}
	}
	for i := 0; i < len(g.Cells) && !g.Over(); i++ {
		if g.Cells[i].Open && g.Cells[i].Near > 0 {
			b.tap(i)
		}
	}
	if g.State == mines.Lost {
		t.Error("lost with correct flags")
	}
	// A number with all its flags is done, so nothing next to it is closed.
	for i, c := range g.Cells {
		if safe(c) && i%g.Columns > 0 && g.Cells[i-1].Open {
			t.Errorf("cell %d is still closed", i)
		}
	}
}

// TestSlideAway puts a finger on a cell and changes its mind.
func TestSlideAway(t *testing.T) {
	b := start(t, 0)
	at := b.page.field.cells[0].Bounds()
	b.X, b.Y, b.Down = at.X0+9, at.Y0+9, true
	b.step()
	if b.page.field.cells[0].face != pressed {
		t.Error("doesn't look pressed")
	}
	b.X += 100
	b.Wait(time.Second)
	b.Down = false
	b.step()
	if b.game().State != mines.Ready || b.game().Left() != b.game().Mines || b.page.field.cells[0].face != closed {
		t.Error("dug or flagged anyway")
	}
}

// TestCornersOfCells taps near every corner: no tap may hit a neighbour.
func TestCornersOfCells(t *testing.T) {
	b := start(t, 1)
	for i := range b.game().Cells {
		at := b.page.field.cells[i].Bounds()
		at.X1, at.Y1 = at.X1-1, at.Y1-1
		for _, p := range [][2]int{{at.X0, at.Y0}, {at.X1, at.Y0}, {at.X0, at.Y1}, {at.X1, at.Y1}} {
			f := b.page.field.Bounds()
			if got := b.page.field.at(p[0]-f.X0, p[1]-f.Y0); got != i {
				t.Fatalf("%v is in cell %d, not %d", p, got, i)
			}
		}
	}
}

func TestFewPixelsAndMemory(t *testing.T) {
	b := start(t, 0)
	b.step()
	shown := b.Shown
	if n := testing.AllocsPerRun(100, b.step); n != 0 || b.Shown != shown {
		t.Errorf("idle: %v allocations a frame, %d frames drawn", n, b.Shown-shown)
	}
	b.tap(20)
	i := b.pick(hidden)
	cell := b.page.field.cells[i].Size()
	at := b.page.field.cells[i].Bounds()
	b.X, b.Y = at.X0+5, at.Y0+5
	// The hidden framebuffer still lacks the last change. Get that over with.
	b.page.field.cells[i].MarkPaint()
	b.step()
	before := b.app.Stats.Pixels
	b.Down = true
	b.step()
	b.step()
	if n := b.app.Stats.Pixels - before; n == 0 || n > 3*cell.W*cell.H {
		t.Errorf("%d pixels for a pressed cell of %v", n, cell)
	}
	b.X += 200 // let go of it, and then hold others
	b.step()
	if n := testing.AllocsPerRun(20, func() {
		b.Down = false
		b.step()
		b.X, b.Y, b.Down = at.X0+5, at.Y0+5, true
		b.Wait(100 * time.Millisecond)
		b.X += 200
		b.step()
	}); n != 0 {
		t.Errorf("%v allocations for a press", n)
	}
}

func TestBestTimesStay(t *testing.T) {
	keep.Use(&keep.Memory{})
	p := New()
	p.levels[0].best, p.levels[2].best = 75, 4000
	keep.Save(keep.Minesweeper, p.encode())
	if q := New(); q.levels[0].best != 75 || q.levels[1].best != 0 || q.levels[2].best != 4000 {
		t.Error(q.levels)
	}
	keep.Save(keep.Minesweeper, []byte{9, 9, 9})
	if q := New(); q.levels[0].best != 0 {
		t.Error("took damaged data")
	}
	keep.Use(&keep.Memory{})
}

// TestGameStays goes on with a game in a new page, as after a restart.
func TestGameStays(t *testing.T) {
	defer keep.Use(&keep.Memory{})
	for i := range screens {
		keep.Use(&keep.Memory{})
		b := start(t, i)
		b.choose("Hard")
		b.tap(20)
		b.hold(b.pick(hidden), 500*time.Millisecond)
		b.Wait(30 * time.Second)
		b.page.Pause()
		keep.Flush()
		old := b.game()

		b = start(t, i)
		g := b.game()
		if b.page.level.name != "Hard" || b.page.clock.Get() < "0:30" || b.page.clock.Get() > "0:32" {
			t.Error(b.name, b.page.level.name, b.page.clock.Get())
		}
		if !slices.Equal(g.Cells, old.Cells) || g.Left() != old.Left() || g.State != old.State {
			t.Fatal(b.name, "another game")
		}
		b.Wait(5 * time.Second)
		if c := b.page.clock.Get(); c < "0:35" || c > "0:37" {
			t.Error(b.name, "the clock is at", c)
		}
		for !b.game().Over() {
			b.tap(b.pick(safe))
		}
		if b.game().State != mines.Won {
			t.Error(b.name, "can't be won")
		}
		keep.Flush()

		// A game that is over isn't kept, but the level is.
		b = start(t, i)
		if b.game().State != mines.Ready || b.page.level.name != "Hard" || b.page.level.best == 0 {
			t.Error(b.name, "after the end:", b.game().State, b.page.level)
		}
	}
	// A game for a screen of another size is no use.
	b := start(t, 0)
	b.tap(20)
	keep.Flush()
	if b = start(t, 1); b.game().State != mines.Ready {
		t.Error("a game of the wrong size")
	}
}
