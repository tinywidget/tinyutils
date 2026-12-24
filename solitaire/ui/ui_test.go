package ui

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"
	"github.com/tinywidget/tinywidget/widgettest"

	"tinyutils/keep"
	"tinyutils/look"
	"tinyutils/solitaire/klondike"
)

var screens = []struct {
	name  string
	w, h  int
	sizes *tw.Sizes
}{{"480", 480, 800, &tw.Regular}, {"320", 320, 480, &tw.Compact}}

const (
	stock  = klondike.Stock
	waste  = klondike.Waste
	home   = klondike.Foundation
	column = klondike.Column
)

type bench struct {
	*widgettest.Screen
	t    *testing.T
	page *Page
	app  *tw.App
	name string
}

// start opens the app with nothing saved.
func start(t *testing.T, i int) *bench {
	keep.Use(&keep.Memory{})
	return restart(t, i)
}

// restart opens it with what was saved before.
func restart(t *testing.T, i int) *bench {
	s := screens[i]
	b := &bench{Screen: widgettest.NewScreen(s.w, s.h), t: t, page: New(), name: s.name}
	b.Density = s.sizes
	b.app = b.Start(b.page)
	b.page.began = b.app.Clock() // it was mounted with another clock
	b.app.SetTheme(&look.Light)
	b.step()
	return b
}

func (b *bench) step()                { b.Wait(1) }
func (b *bench) rest()                { b.Wait(300 * time.Millisecond) }
func (b *bench) game() *klondike.Game { return b.page.table.game }

func (b *bench) shot(name string) {
	b.step()
	if dir := os.Getenv("SHOTS"); dir != "" {
		if err := b.SavePNG(filepath.Join(dir, "solitaire-"+b.name+"-"+name+".png")); err != nil {
			b.t.Fatal(err)
		}
	}
}

// at is where one can touch card n of a pile, counted from the top one, 1, or
// a pile without cards.
func (b *bench) at(p klondike.Pile, n int) (x, y int) {
	table, cards := b.page.table, b.game().Cards(p)
	from, at := table.Bounds(), table.spot(p)
	if n = min(n, len(cards)); n > 0 {
		at = table.cards[cards[len(cards)-n]].to
	}
	return from.X0 + at.X + b.app.Theme().Px(10), from.Y0 + at.Y + b.app.Theme().Px(8)
}

func (b *bench) tap(p klondike.Pile, n int) {
	b.TapAt(b.at(p, n))
	b.rest()
}

// grab puts the finger on a card and moves it to x, y in some frames.
func (b *bench) grab(p klondike.Pile, n int, x, y int) {
	b.X, b.Y = b.at(p, n)
	b.Down = true
	b.step()
	fromX, fromY := b.X, b.Y
	for i := 1; i <= 8; i++ {
		b.X, b.Y = fromX+(x-fromX)*i/8, fromY+(y-fromY)*i/8
		b.step()
	}
}

func (b *bench) letGo() {
	b.Down = false
	b.step()
}

// dragTo drags cards to a pile.
func (b *bench) dragTo(p klondike.Pile, n int, to klondike.Pile) {
	x, y := b.at(to, min(1, len(b.game().Cards(to))))
	b.grab(p, n, x+5, y+9)
	b.letGo()
	b.rest()
}

// tidy checks that all cards are at rest where they belong, on the screen.
func (b *bench) tidy() {
	b.t.Helper()
	table := b.page.table
	for i := range len(table.cards) {
		c := table.cards[i]
		if c.moving() || c.at != c.to {
			b.t.Fatalf("%s: card %d is at %v and not at %v", b.name, i, c.at, c.to)
		}
		in := table.Bounds()
		if full := table.area(c.at, 0).Add(paint.Point{X: in.X0, Y: in.Y0}); !in.Covers(full) {
			b.t.Fatalf("%s: card %d sticks out: %v", b.name, i, full)
		}
	}
}

// same checks that what is on the screen is what painting all of it afresh
// gives, so that nothing was left behind.
func (b *bench) same() {
	b.t.Helper()
	b.step()
	was := append([]uint16(nil), b.Pixels()...)
	b.app.SetTheme(b.app.Theme())
	b.step()
	for i, p := range b.Pixels() {
		if p != was[i] {
			b.t.Fatalf("%s: old pixels at %d, %d", b.name, i%b.W, i/b.W)
		}
	}
}

const (
	spades = klondike.Card(iota * klondike.Ranks)
	hearts
	clubs
	diamonds
)

// lie is where cards are. All others are in the stock, which has room for 24.
type lie struct {
	draw  int
	home  [4]int // cards on the foundations
	piles map[klondike.Pile][]klondike.Card
	down  map[klondike.Pile]int
}

// lay starts a game with cards as in l. It goes the way of a saved game.
func (b *bench) lay(l lie) {
	b.t.Helper()
	var used [klondike.Deck]bool
	var at [klondike.Piles][]klondike.Card
	for i, n := range l.home {
		for r := range n {
			at[int(home)+i] = append(at[int(home)+i], klondike.Card(i*klondike.Ranks+r))
		}
	}
	for p, cards := range l.piles {
		at[p] = append(at[p], cards...)
	}
	for _, cards := range at {
		for _, c := range cards {
			used[c] = true
		}
	}
	for c := range used {
		if !used[c] {
			at[stock] = append(at[stock], klondike.Card(c))
		}
	}
	data := []byte{byte(max(l.draw, 1)), 0, 0}
	for p, cards := range at {
		data = append(data, byte(len(cards)), byte(l.down[klondike.Pile(p)]))
		for _, c := range cards {
			data = append(data, byte(c))
		}
	}
	g := klondike.Restore(append(data, 0, 0))
	if g == nil {
		b.t.Fatal("these cards can't lie like that")
	}
	b.page.table.show(g)
	b.page.started = true
	b.page.refresh()
	b.step()
	b.tidy()
}

// run is n cards from c on down, in turns of c's suit and other.
func run(c, other klondike.Card, n int) (cards []klondike.Card) {
	for i := range n {
		s := c / klondike.Ranks * klondike.Ranks
		if i%2 == 1 {
			s = other
		}
		cards = append(cards, s+c%klondike.Ranks-klondike.Card(i))
	}
	return
}

// middle is a position with something for every kind of move.
func middle() lie {
	return lie{
		home: [4]int{2, 1, 0, 3},
		piles: map[klondike.Pile][]klondike.Card{
			waste:      {spades + 10, clubs + 8, diamonds + 4},
			column:     append([]klondike.Card{clubs + 1, clubs + 3, diamonds + 12}, run(hearts+8, clubs, 3)...),
			column + 1: {hearts + 11, spades + 3, spades + 4, spades + 9},
			column + 2: {hearts + 10, spades + 5, spades + 2},
			column + 3: {hearts + 12, clubs + 12, hearts + 1},
			column + 4: {spades + 12},
			column + 5: {clubs + 10, spades + 6, clubs + 4, diamonds + 10, hearts + 7},
		},
		down: map[klondike.Pile]int{column: 3, column + 1: 3, column + 2: 2, column + 3: 2, column + 5: 4},
	}
}

func TestTap(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		b.shot("fresh-light")
		b.lay(middle())
		b.tap(column+2, 1) // the 3 of spades
		if g := b.game(); len(g.Cards(home)) != 3 || g.Down(column+2) != 1 {
			t.Fatal("not on the foundation, or nothing turned over")
		}
		b.same()
		b.tap(column, 3) // 9, 8, 7 on the 10 of spades
		if g := b.game(); len(g.Cards(column+1)) != 7 || g.Down(column) != 2 {
			t.Fatal("the run didn't move")
		}
		b.same()
		moves := b.game().Moves
		b.tap(column+4, 1) // a king that leaves nothing
		b.tap(column+6, 0)
		b.tap(home+3, 1)
		b.tap(column, 2)
		if b.game().Moves != moves {
			t.Error("moved a card without a reason")
		}
		b.tap(stock, 1)
		if len(b.game().Cards(waste)) != 4 {
			t.Error("drew nothing")
		}
		b.tidy()
		b.same()
		for b.game().CanUndo() {
			b.Tap(b.page.undo)
			b.rest()
			b.tidy()
			b.same()
		}
		if len(b.game().Cards(column)) != 6 || b.page.moves.Get() != "0 moves" || b.page.undo.OnPressed != nil {
			t.Error("undone wrong", b.page.moves.Get())
		}
	}
}

func TestDrag(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		b.lay(middle())
		b.dragTo(column, 3, column+1)
		if len(b.game().Cards(column+1)) != 7 {
			t.Fatal("the run didn't move")
		}
		b.dragTo(home+3, 1, column+3) // nonsense: a red 3 on a red 2
		b.dragTo(column+3, 1, home+3) // on the wrong foundation, which is fine
		if len(b.game().Cards(home+1)) != 2 {
			t.Error("the 2 of hearts isn't on its foundation")
		}
		b.dragTo(column+4, 1, column+6) // a king
		if len(b.game().Cards(column+6)) != 1 {
			t.Error("the king didn't move")
		}
		b.tidy()
		b.same()

		moves := b.game().Moves
		x, y := b.at(column+4, 0)
		b.grab(column+1, 3, x, y+b.H/4)
		b.shot("dragging-light")
		b.app.SetTheme(&look.Dark)
		b.shot("dragging-dark")
		b.app.SetTheme(&look.Light)
		c := b.page.table.cards[clubs+7]
		if !c.held || c.at == c.to {
			t.Error("the run doesn't follow")
		}
		b.letGo()
		if !c.gliding {
			t.Error("doesn't glide back")
		}
		b.Wait(60 * time.Millisecond)
		if c.at == c.to || !c.gliding {
			t.Error("jumped back")
		}
		b.rest()
		b.tidy()
		b.same()
		if b.game().Moves != moves {
			t.Error("a wrong place was a move")
		}

		// Something covers the page while a finger holds a card.
		b.grab(column+1, 3, x, y)
		b.page.askNew()
		b.letGo()
		b.TapAt(5, 5)
		b.rest()
		b.tidy()
		b.same()
		if b.game().Moves != moves || b.app.CanPop() {
			t.Error("moved anyway")
		}
	}
}

func TestLongColumn(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		b.lay(lie{draw: 3, piles: map[klondike.Pile][]klondike.Card{
			column + 6: append([]klondike.Card{hearts, spades + 1, hearts + 2, spades + 3, hearts + 4, diamonds}, run(spades+12, diamonds, 13)...),
			column + 5: {diamonds + 12, clubs + 12, clubs + 11, clubs + 10, clubs + 9, clubs + 8},
			column + 2: {hearts + 12, hearts + 11},
			column + 3: {hearts + 10, hearts + 9, hearts + 8},
			waste:      {diamonds + 6, diamonds + 4, diamonds + 8},
		}, down: map[klondike.Pile]int{column + 6: 6, column + 5: 5, column + 2: 1, column + 3: 2}})
		b.shot("long-light")
		b.app.SetTheme(&look.Dark)
		b.shot("long-dark")
		_, closer := b.at(column+6, 2)
		_, y := b.at(column+6, 1)
		if least := b.app.Theme().Px(22); y-closer < least {
			t.Errorf("%s: only %d pixels of a card can be seen, not %d", b.name, y-closer, least)
		}
		b.dragTo(column+6, 13, column+1)
		if len(b.game().Cards(column+1)) != 13 {
			t.Error("the long run didn't move")
		}
		b.tidy()
		b.same()
	}
}

// ending is a game that can finish by itself.
func ending(draw int) lie {
	return lie{draw: draw, home: [4]int{9, 8, 9, 9}, piles: map[klondike.Pile][]klondike.Card{
		column:     run(spades+12, diamonds, 4),
		column + 1: run(hearts+12, clubs, 4),
		column + 2: run(diamonds+12, spades, 2),
		column + 3: run(clubs+12, hearts, 2),
		column + 4: run(diamonds+10, spades, 2),
		column + 5: {hearts + 8},
		column + 6: run(clubs+10, hearts, 2),
	}}
}

func TestFinish(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		l := ending(1)
		delete(l.piles, column+5) // so the 9 of hearts is in the stock
		b.lay(l)
		if !b.page.canFinish.Get() {
			t.Fatal("no button to finish with")
		}
		b.shot("finish")
		b.page.played = 75 * time.Second
		b.finish()
		b.Wait(400 * time.Millisecond)
		b.tap(column, 1) // disturbs nothing
		b.shot("finishing")
		b.Wait(4 * time.Second)
		if !b.game().Won() || !b.page.over.Get() || b.page.best[0] < 76 || b.page.best[0] > 80 || b.page.best[1] != 0 {
			t.Fatal("not won", b.page.best)
		}
		b.tidy()
		b.same()
		b.shot("won-light")
		b.app.SetTheme(&look.Dark)
		b.shot("won-dark")
		s := b.page.seconds()
		b.Wait(5 * time.Second)
		if b.page.seconds() != s {
			t.Error("the clock goes on")
		}
		keep.Flush()
		best := b.page.best

		// After a restart there is another game, but the best time is there.
		b = restart(t, i)
		if b.game().Won() || b.page.started || b.page.best != best || b.page.seconds() != 0 {
			t.Error("started with a game that is over", b.page.best)
		}
		// A slower game in the other mode, and Undo in the middle.
		b.lay(ending(3))
		b.finish()
		b.Wait(300 * time.Millisecond)
		b.Tap(b.page.undo)
		b.Wait(time.Second)
		if b.game().Won() || !b.page.canFinish.Get() || b.page.table.locked {
			t.Error("Undo didn't stop it")
		}
		b.finish()
		b.Wait(5 * time.Second)
		if b.page.best[0] != best[0] || b.page.best[1] == 0 {
			t.Error("best times", b.page.best)
		}
	}
}

func (b *bench) finish() {
	b.Tap(find(b.page, func(w tw.Widget) bool { f, ok := w.(*tw.FilledButton); return ok && f.Label == "Finish" }))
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

// choose taps a row of the dialog. That is a page of its own, which a test
// can't look into, so go by where its rows have to be.
func (b *bench) choose(row int) {
	th := b.app.Theme()
	bottom := b.H / 2
	text := 0
	if b.page.started && !b.game().Won() {
		f := th.Fonts[tw.BodyMedium]
		for rest := "This ends the game that you are playing."; rest != ""; text += f.Height() {
			_, rest = f.Line(rest, b.W*7/10)
		}
		text += 5 * th.Grid
	}
	bottom += (14*th.Grid + th.Fonts[tw.TitleLarge].Height() + text + 10*th.Grid + 2*th.TileHeight + th.ButtonHeight) / 2
	b.TapAt(b.W/2, bottom-12*th.Grid-th.ButtonHeight-(2*(1-row)+1)*th.TileHeight/2)
	b.rest()
}

func TestNewGame(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		b.tap(stock, 1)
		b.Wait(10 * time.Second)
		if s := b.page.seconds(); s < 9 || s > 11 {
			t.Error(s, "seconds")
		}
		ask := func() {
			b.Tap(find(b.page, func(w tw.Widget) bool { s, ok := w.(*look.SoftButton); return ok && s.Label == "New" }))
			b.step()
		}
		ask()
		b.shot("ask")
		// The clock stops while it asks, and goes on if they don't want to.
		s, g := b.page.seconds(), b.game()
		b.Wait(5 * time.Second)
		if b.page.seconds() != s || !b.app.CanPop() {
			t.Error("the clock goes on under the dialog")
		}
		b.TapAt(5, 5)
		b.Wait(3 * time.Second)
		if b.page.seconds() < s+2 || b.game() != g || b.app.CanPop() {
			t.Error("the game didn't go on")
		}
		ask()
		b.choose(1)
		if b.app.CanPop() || b.game() == g || b.game().Draw != 3 || b.page.seconds() != 0 || b.page.started {
			t.Fatal("no new game of draw three")
		}
		b.tidy()
		b.same()
		b.tap(stock, 1)
		b.tap(stock, 1)
		if len(b.game().Cards(waste)) != 6 {
			t.Error(len(b.game().Cards(waste)), "cards in the waste")
		}
		b.same()
		b.shot("three-light")
		b.app.SetTheme(&look.Dark)
		b.shot("three-dark")
		for range 7 { // up to turning the waste over
			b.tap(stock, 1)
			b.tidy()
			b.same()
		}
		if len(b.game().Cards(stock)) != 24 {
			t.Error("the waste isn't back")
		}
		b.Tap(b.page.undo)
		b.rest()
		b.tidy()
		b.same()
		if len(b.game().Cards(waste)) != 24 {
			t.Error("the waste wasn't put back")
		}
	}
}

func TestSave(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		b.page.newGame(3)
		b.tap(stock, 1)
		for p := column; p < klondike.Piles; p++ {
			b.tap(p, 1)
		}
		b.Wait(42 * time.Second)
		b.page.Pause()
		keep.Flush()
		saved := keep.Load(keep.Solitaire)
		was, s := b.game(), b.page.seconds()

		b = restart(t, i)
		g := b.game()
		if !bytes.Equal(g.Append(nil), was.Append(nil)) || g == was || b.page.seconds() != s || s < 42 {
			t.Fatal("another game after a restart, at", b.page.seconds())
		}
		if b.page.undo.OnPressed == nil || b.page.mode.Get() != "Draw three" {
			t.Error("the buttons don't fit the game")
		}
		b.tidy()
		b.Wait(3 * time.Second)
		if b.page.seconds() < s+2 {
			t.Error("the clock stands still")
		}
		for g.CanUndo() {
			b.Tap(b.page.undo)
		}
		b.rest()
		b.tidy()

		// Damaged, too short, of another version, or nothing.
		for _, damage := range [][]byte{nil, {}, {version}, saved[:saveHead], saved[:len(saved)-1], append([]byte{version + 1}, saved[1:]...)} {
			keep.Use(&keep.Memory{})
			keep.Save(keep.Solitaire, damage)
			if b := restart(t, i); b.page.started || b.page.seconds() != 0 || b.game().CanUndo() {
				t.Errorf("took %d damaged bytes", len(damage))
			}
		}
		for at := range saved {
			for _, to := range []byte{0, 1, 77, 255} {
				p := &Page{table: newTable()}
				b := bytes.Clone(saved)
				b[at] = to
				p.decode(b) // klondike's tests look at what comes out
			}
		}
	}
	if saveMax > keep.Max {
		t.Error("too long to be saved:", saveMax)
	}
}

// TestCovered closes the page and opens it again, like the launcher.
func TestCovered(t *testing.T) {
	keep.Use(&keep.Memory{})
	b := &bench{Screen: widgettest.NewScreen(480, 800), t: t, page: New()}
	b.app = b.Start(&tw.Scaffold{})
	b.app.Push(b.page)
	b.Wait(time.Second)
	b.tap(stock, 1)
	b.Wait(5 * time.Second)
	b.app.Pop()
	b.Wait(time.Second)
	s := b.page.seconds()
	b.Wait(time.Minute)
	if b.page.seconds() != s || s < 5 {
		t.Error("the clock goes on, at", b.page.seconds())
	}
	keep.Flush()
	if p := New(); p.seconds() != s {
		t.Error("the time wasn't saved")
	}
	b.app.Push(b.page)
	b.Wait(2 * time.Second)
	if b.page.seconds() < s+1 || len(b.game().Cards(waste)) != 1 {
		t.Error("doesn't go on")
	}
}

func TestFewPixelsAndMemory(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		b.lay(middle())
		b.tap(stock, 1)
		b.Wait(2 * time.Second)
		table := b.page.table
		one := table.cardW * table.cardH

		// Idle, while the clock goes.
		shown := b.Shown
		if n := testing.AllocsPerRun(300, func() { b.Wait(16 * time.Millisecond) }); n != 0 || b.Shown-shown > 20 {
			t.Errorf("idle: %v allocations, %d of 300 frames drawn", n, b.Shown-shown)
		}

		measure := func(what string, most int, f func()) {
			t.Helper()
			f() // the first time makes the corners
			frames, pixels := b.app.Stats.Frames, b.app.Stats.Pixels
			allocs := testing.AllocsPerRun(20, f)
			n := (b.app.Stats.Pixels - pixels) / max(b.app.Stats.Frames-frames, 1)
			t.Logf("%s, %s: %d pixels a frame, %.1f cards or %.1f%% of the screen", b.name, what, n,
				float64(n)/float64(one), float64(n)*100/float64(b.W*b.H))
			if allocs != 0 || n > most {
				t.Errorf("%s, %s: %v allocations, %d pixels, more than %d", b.name, what, allocs, n, most)
			}
		}
		// 6 pixels a frame each way is 500 a second.
		shake := func() {
			for i := range 20 {
				d := 6
				if i >= 10 {
					d = -d
				}
				b.X, b.Y = b.X+d, b.Y+d
				b.step()
			}
		}
		x, y := b.at(column+6, 0)
		b.grab(waste, 1, x-60, y+60)
		measure("dragging a card", 2*one, shake)
		b.letGo()
		b.rest()
		b.grab(column, 3, x-60, y+60)
		measure("dragging three cards", 4*one, shake)
		b.letGo()
		b.rest()
		measure("holding still", 1, func() { b.step() })

		// Gliding: the finger lets go in the wrong place again and again.
		px, py := b.at(column, 3)
		measure("gliding three cards", 9*one, func() {
			b.X, b.Y, b.Down = px, py, true
			b.step()
			b.X, b.Y = x-60, y+60
			b.step()
			b.Down = false
			for range 15 {
				b.Wait(16 * time.Millisecond)
			}
		})
	}
}
