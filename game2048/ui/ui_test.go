package ui

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"
	"github.com/tinywidget/tinywidget/widgettest"

	"tinyutils/game2048/board"
	"tinyutils/keep"
	"tinyutils/look"
)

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
	return b
}

func (b *bench) step() { b.Wait(1) }

func (b *bench) shot(name string) {
	b.step()
	if dir := os.Getenv("SHOTS"); dir != "" {
		if err := b.SavePNG(filepath.Join(dir, "2048-"+b.name+"-"+name+".png")); err != nil {
			b.t.Fatal(err)
		}
	}
}

// set puts tiles on the board as if they had been played.
func (b *bench) set(cells board.Cells, score uint32) {
	b.page.game.Cells, b.page.game.Score = cells, score
	b.page.best = max(b.page.best, score)
	b.page.changed()
	b.step()
}

// swipe moves a finger from the middle of the tiles, in a few frames.
func (b *bench) swipe(dx, dy int) {
	b.X, b.Y, b.Down = b.W/2, b.H/2, true
	b.step()
	for range 4 {
		b.X, b.Y = b.X+dx/4, b.Y+dy/4
		b.step()
	}
	b.Down = false
	b.step()
}

func (b *bench) settle() { b.Wait(400 * time.Millisecond) }

func find[W tw.Widget](w tw.Widget, ok func(W) bool) (found W) {
	if f, is := w.(W); is && ok(f) {
		return f
	}
	for i := range w.ChildCount() {
		if f := find(w.ChildAt(i), ok); tw.Widget(f) != tw.Widget(found) {
			return f
		}
	}
	return
}

func (b *bench) soft(label string) *look.SoftButton {
	return find(b.page, func(w *look.SoftButton) bool { return w.Text() == label })
}

func (b *bench) filled(label string) *tw.FilledButton {
	return find(b.page, func(w *tw.FilledButton) bool { return w.Label == label })
}

func (b *bench) theme() {
	b.Tap(find(b.page, func(*look.ThemeButton) bool { return true }))
	b.step()
}

// shows checks that the tiles on the screen are those of the game.
func (b *bench) shows() {
	b.t.Helper()
	for i := range b.page.field.tiles {
		w := &b.page.field.tiles[i]
		if w.power != b.page.game.Cells[i] || w.more != 0 {
			b.t.Fatalf("%s: cell %d shows %d, %d bigger, but is %d", b.name, i, w.power, w.more, b.page.game.Cells[i])
		}
	}
}

func count(c board.Cells) (n int) {
	for _, p := range c {
		if p > 0 {
			n++
		}
	}
	return
}

func TestSwipes(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		if count(b.page.game.Cells) != 2 {
			t.Fatal("begins with", b.page.game.Cells)
		}
		b.shows()
		b.shot("start")
		for _, s := range []struct{ dx, dy, corner int }{{-80, 0, 0}, {80, 0, 3}, {0, -80, 0}, {0, 80, 12}, {-90, 30, 0}, {-12, 0, 0}} {
			b.set(board.Cells{5: 4}, 0)
			b.swipe(s.dx, s.dy)
			b.settle()
			b.shows()
			want := map[bool]int{true: 4 + s.corner, false: 1 + s.corner}[s.dx != 0]
			if b.page.game.Cells[want] != 4 || count(b.page.game.Cells) != 2 {
				t.Errorf("%s: %v gave %v", b.name, s, b.page.game.Cells)
			}
		}
		// Too short, or too slanting to tell.
		for _, s := range [][2]int{{8, 0}, {0, -8}, {60, 60}, {0, 0}} {
			b.set(board.Cells{5: 4}, 0)
			b.swipe(s[0], s[1])
			if b.page.game.Cells != (board.Cells{5: 4}) && s != [2]int{60, 60} {
				t.Error("moved by", s)
			}
		}
		// A quick one that is seen only when the finger has gone.
		b.set(board.Cells{5: 4}, 0)
		b.X, b.Y, b.Down = 100, b.H/2, true
		b.step()
		b.X, b.Down = 200, false
		b.step()
		if b.page.game.Cells[7] != 4 {
			t.Error("missed a quick swipe")
		}
	}
}

func TestSlide(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		b.set(board.Cells{0: 1, 3: 1, 4: 3, 8: 5, 9: 5, 10: 6, 15: 2}, 100)
		b.page.move(board.Right)
		b.Wait(48 * time.Millisecond)
		x := b.page.field.tiles[0].Bounds().X0
		if x <= b.page.field.tiles[12].Bounds().X0 || x >= b.page.field.tiles[3].Bounds().X0 {
			t.Error("the tile isn't on its way:", x)
		}
		b.shot("sliding")
		b.Wait(90 * time.Millisecond)
		if b.page.field.phase != growing {
			t.Error("takes too long")
		}
		b.shot("growing")
		b.settle()
		b.shows()
		if b.page.game.Score != 100+4+64 || b.page.score.Get() != "168" || b.page.high.Get() != "168" {
			t.Error(b.page.game.Score, b.page.score.Get(), b.page.high.Get())
		}
		b.shot("light")
		b.theme()
		b.shot("dark")
	}
}

// TestFastSwipes makes a move in every frame. All of them count.
func TestFastSwipes(t *testing.T) {
	b := start(t, 0)
	moves := []board.Direction{board.Left, board.Up, board.Right, board.Down}
	b.set(board.Cells{5: 1}, 0)
	for n := range 60 {
		b.page.move(moves[n%4])
		b.step()
		if b.page.game.Over() {
			break
		}
	}
	b.settle()
	b.shows()

	b = start(t, 0)
	b.set(board.Cells{5: 6}, 0)
	b.swipe(-80, 0)
	b.swipe(0, 80)
	b.swipe(80, 0)
	b.settle()
	b.shows()
	moved := 0
	for b.page.game.Undo() {
		moved++
	}
	if moved != 3 {
		t.Error("only", moved, "of 3 swipes counted")
	}
}

func TestUndoAndNewGame(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		undo := b.soft("Undo")
		if undo.OnPressed != nil {
			t.Error("nothing to undo yet")
		}
		b.set(board.Cells{1, 1, 5}, 0)
		b.swipe(-80, 0)
		b.Tap(undo) // while the tiles still move
		b.settle()
		b.shows()
		if b.page.game.Cells != (board.Cells{1, 1, 5}) || b.page.score.Get() != "0" || undo.OnPressed != nil {
			t.Error("not undone:", b.page.game.Cells, b.page.score.Get())
		}
		b.swipe(-80, 0)
		b.settle()
		b.Tap(b.soft("New game"))
		b.shot("ask")
		if !b.app.CanPop() {
			t.Fatal("didn't ask")
		}
		b.TapAt(3, 3) // next to the dialog
		b.step()
		if b.page.game.Score == 0 || b.app.CanPop() {
			t.Error("not cancelled")
		}
		b.page.newGame()
		b.settle()
		b.shows()
		if b.page.score.Get() != "0" || b.page.high.Get() != "4" || count(b.page.game.Cells) != 2 {
			t.Error("not a new game")
		}
		b.Tap(b.soft("New game")) // nothing to lose
		if b.app.CanPop() {
			t.Error("asked without a reason")
		}
	}
}

func TestGoal(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		b.set(board.Cells{10, 10, 9, 8, 4, 5, 6, 7, 3, 2, 1}, 18000)
		b.swipe(-80, 0)
		b.settle()
		b.shot("2048")
		if b.page.message.Get() != "You made 2048!" {
			t.Fatal(b.page.message.Get())
		}
		cells := b.page.game.Cells
		b.swipe(0, 80)
		if b.page.game.Cells != cells {
			t.Error("moved before the answer")
		}
		b.Tap(b.filled("Keep going"))
		b.settle()
		b.swipe(0, 80)
		b.settle()
		if b.page.game.Cells == cells || b.page.message.Get() != "" || b.page.reached.Get() {
			t.Error("doesn't go on")
		}
		b.set(board.Cells{17, 16, 15, 14, 10, 11, 12, 13, 9, 8, 7, 6, 2, 3, 4, 5}, 3000000)
		b.shot("all")
		if b.page.message.Get() != "No more moves." || b.filled("New game") == nil {
			t.Error("not over:", b.page.message.Get())
		}
		b.theme()
		b.shot("all-dark")
		b.Tap(b.filled("New game"))
		b.settle()
		b.shows()
		if !b.page.playing.Get() || b.page.high.Get() != "3000000" {
			t.Error("no new game, or the best score is lost")
		}
	}
}

// TestRestart is a power cut.
func TestRestart(t *testing.T) {
	b := start(t, 0)
	for range 10 {
		b.swipe(-80, 0)
		b.swipe(0, 80)
		b.swipe(80, 0)
	}
	want, best := *b.page.game, b.page.best
	keep.Flush()
	b = restart(t, 1)
	b.shows()
	if *b.page.game != want || b.page.best != best || best == 0 {
		t.Error("another game after a restart")
	}
	if b.soft("Undo").OnPressed == nil {
		t.Error("can't undo after a restart")
	}
	// A page that is only looked at saves nothing.
	m := &keep.Memory{}
	keep.Use(m)
	b = restart(t, 1)
	keep.Flush()
	if m.Erased != 0 {
		t.Error("saved without a change")
	}
}

func TestDamaged(t *testing.T) {
	b := start(t, 0)
	b.swipe(-80, 0)
	b.swipe(0, 80)
	good := append([]byte(nil), b.page.encode()...)
	if len(good) > keep.Max || headSize+board.MaxSize > keep.Max {
		t.Error("too long to be saved")
	}
	other := append([]byte(nil), good...)
	other[0]++
	bad := append([]byte(nil), good...)
	bad[headSize+3] = 200
	for i, v := range [][]byte{{}, {version}, other, bad, good[:len(good)-1], good[:headSize], make([]byte, keep.Max)} {
		keep.Use(&keep.Memory{})
		if err := keep.Save(keep.Game2048, v); err != nil {
			t.Fatal(err)
		}
		b := restart(t, 0)
		if b.page.best != 0 || count(b.page.game.Cells) != 2 {
			t.Error("took damaged data", i)
		}
	}
}

// TestCloseWhileSliding leaves the page in the middle of a move.
func TestCloseWhileSliding(t *testing.T) {
	keep.Use(&keep.Memory{})
	s := widgettest.NewScreen(480, 800)
	home, page := &tw.Scaffold{}, New()
	app := s.Start(home)
	app.Push(page)
	s.Wait(time.Second)
	page.game.Cells = board.Cells{5: 1}
	page.changed()
	app.Pop()
	page.move(board.Left)
	s.Wait(16 * time.Millisecond)
	app.Push(home2()) // ends the slide of the page, and so takes it away at once
	if page.App() != nil {
		t.Fatal("still there")
	}
	s.Wait(time.Second)
	app.Pop()
	s.Wait(time.Second)
	app.Push(page)
	s.Wait(time.Second)
	(&bench{t: t, page: page}).shows()
	if page.game.Cells[4] != 1 {
		t.Error(page.game.Cells)
	}
}

func home2() tw.Widget { return &tw.Scaffold{} }

func TestTyping(t *testing.T) {
	b := start(t, 0)
	for _, c := range []struct {
		r    rune
		want int
	}{{'a', 4}, {'d', 7}, {'w', 1}, {'s', 13}} {
		b.set(board.Cells{5: 4}, 0)
		b.page.Type(c.r)
		b.settle()
		if b.page.game.Cells[c.want] != 4 {
			t.Errorf("%c: %v", c.r, b.page.game.Cells)
		}
		b.page.Type('u')
	}
}

func TestNoMemoryInFrames(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		b.settle()
		shown := b.Shown
		if n := testing.AllocsPerRun(100, b.step); n != 0 || b.Shown != shown {
			t.Errorf("idle: %v allocations a frame, %d frames drawn", n, b.Shown-shown)
		}
		full := board.Cells{1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8}
		b.set(full, 0)
		b.page.move(board.Left) // once, for the masks of the corners
		b.settle()
		b.set(full, 0)
		b.page.move(board.Left)
		before, frames := b.app.Stats.Pixels, b.Shown
		if n := testing.AllocsPerRun(20, b.step); n != 0 {
			t.Errorf("%v allocations a frame while tiles move", n)
		}
		frames = b.Shown - frames
		t.Logf("%s: a full board takes %d frames, with %d pixels each", b.name, frames, (b.app.Stats.Pixels-before)/frames)
		b.set(board.Cells{12: 1}, 0)
		b.settle()
		b.page.move(board.Right)
		before, frames = b.app.Stats.Pixels, b.Shown
		b.settle()
		frames = b.Shown - frames
		n, cell := (b.app.Stats.Pixels-before)/frames, b.page.field.tiles[15].Size()
		if n > 4*cell.W*cell.H {
			t.Errorf("%s: %d pixels a frame for one tile of %v", b.name, n, cell)
		}
	}
}

// TestReadable checks the contrast of all numbers with their tiles.
func TestReadable(t *testing.T) {
	light := func(c paint.Color) float64 {
		p := c.Pixel()
		l := 0.0
		for _, ch := range []struct{ v, weight float64 }{
			{float64(p>>11) / 31, 0.2126}, {float64(p>>5&63) / 63, 0.7152}, {float64(p&31) / 31, 0.0722},
		} {
			l += ch.weight * linear(ch.v)
		}
		return l + 0.05
	}
	for _, dark := range []bool{false, true} {
		for power := 1; power < len(labels); power++ {
			back, front := colours(uint8(power), dark)
			a, b := light(back), light(front)
			if r := max(a, b) / min(a, b); r < 4.5 {
				t.Errorf("%s, dark %v: contrast %.1f", labels[power], dark, r)
			}
		}
	}
}

func linear(v float64) float64 {
	if v <= 0.04 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}
