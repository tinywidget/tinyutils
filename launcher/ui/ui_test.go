package ui

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
	"weak"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"
	"github.com/tinywidget/tinywidget/widgettest"

	calculator "tinyutils/calculator/ui"
	"tinyutils/look"
	minesweeper "tinyutils/minesweeper/ui"
	timer "tinyutils/timer/ui"
)

var screens = []struct {
	name  string
	w, h  int
	sizes *tw.Sizes
}{{"480", 480, 800, &tw.Regular}, {"320", 320, 480, &tw.Compact}}

// bench is the launcher on a pretend board, whose memory for layers is
// counted: a real one never gets it back.
type bench struct {
	*widgettest.Screen
	t      *testing.T
	home   *Home
	app    *tw.App
	now    time.Time
	name   string
	layers int
	pixels int // in them
}

func (b *bench) NewLayer(w, h int) []uint16 {
	b.layers++
	b.pixels += w * h
	return make([]uint16, w*h)
}

func (b *bench) Flush(paint.Image, paint.Rect) {}

func (b *bench) Copy(dst paint.Image, x, y int, src paint.Image, from paint.Rect) error {
	for i := range from.H() {
		copy(dst.Pix[(y+i)*dst.W+x:][:from.W()], src.Pix[(from.Y0+i)*src.W+from.X0:])
	}
	return nil
}

func start(t *testing.T, i int) *bench {
	s := screens[i]
	b := &bench{Screen: widgettest.NewScreen(s.w, s.h), t: t, home: New(), name: s.name, now: time.Unix(0, 0)}
	b.Density = s.sizes
	b.app = tw.NewApp(b, b, b.home)
	b.app.Clock = func() time.Time { return b.now }
	b.app.SetTheme(&look.Light)
	b.wait(100 * time.Millisecond)
	return b
}

func (b *bench) step() {
	b.now = b.now.Add(16 * time.Millisecond)
	if _, err := b.app.Step(); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) wait(d time.Duration) {
	for ; d > 0; d -= 16 * time.Millisecond {
		b.step()
	}
}

// tapAt also waits for a page to slide.
func (b *bench) tapAt(x, y int) {
	b.X, b.Y, b.Down = x, y, true
	b.step()
	b.Down = false
	b.wait(400 * time.Millisecond)
}

func (b *bench) tap(w tw.Widget) {
	b.t.Helper()
	if t, ok := w.(*tile); ok {
		b.reach(t)
	}
	if w == nil || w.Base().App() == nil {
		b.t.Fatalf("%s: no %T on the screen", b.name, w)
	}
	at := b.app.OnScreen(w)
	b.tapAt((at.X0+at.X1)/2, (at.Y0+at.Y1)/2)
}

// reach scrolls to a tile.
func (b *bench) reach(t *tile) {
	at := b.app.OnScreen(t)
	view := find[*tw.SingleChildScrollView](b.home, nil)
	if at.Y1 > b.H {
		view.ScrollTo(view.Offset() + at.Y1 - b.H)
	} else if bar := b.app.Theme().AppBarHeight; at.Y0 < bar {
		view.ScrollTo(view.Offset() + at.Y0 - bar)
	} else {
		return
	}
	b.wait(2 * time.Second)
}

func (b *bench) shot(name string) {
	if dir := os.Getenv("SHOTS"); dir != "" {
		if err := b.SavePNG(filepath.Join(dir, "launcher-"+b.name+"-"+name+".png")); err != nil {
			b.t.Fatal(err)
		}
	}
}

// find returns the first widget in w of a type, for which ok is true.
func find[W tw.Widget](w tw.Widget, ok func(W) bool) (found W) {
	if f, is := w.(W); is && (ok == nil || ok(f)) {
		return f
	}
	if v, is := w.(*tw.SingleChildScrollView); is && tw.Widget(v.Child) != nil { // it doesn't tell
		return find(v.Child, ok)
	}
	for i := range w.ChildCount() {
		if f := find(w.ChildAt(i), ok); tw.Widget(f) != tw.Widget(found) {
			return f
		}
	}
	return
}

// text returns whether w shows a text.
func (b *bench) text(w tw.Widget, s string) bool {
	return find(w, func(t *tw.Text) bool { return t.Value != nil && t.Value.Get() == s }) != nil
}

func (b *bench) button(label string) {
	b.t.Helper()
	page := b.home.open.page
	if f := find(page, func(w *tw.FilledButton) bool { return w.Label == label }); f != nil {
		b.tap(f)
		return
	}
	// The timer's softer buttons are TextButtons inside another type.
	b.tap(find(page, func(w interface {
		tw.Widget
		Text() string
	}) bool {
		return w.Text() == label
	}))
}

// open taps the tile of an app and returns its page.
func open[P tw.Widget](b *bench, name string) P {
	b.t.Helper()
	for _, t := range b.home.tiles {
		if t.name == name {
			b.tap(t)
			if b.home.open != t {
				b.t.Fatal(b.name, name, "didn't open")
			}
			return t.page.child.(P)
		}
	}
	panic(name)
}

func (b *bench) back() {
	b.t.Helper()
	b.tap(find[*look.BackButton](b.home.open.page, nil))
	if b.home.open != nil || b.app.CanPop() {
		b.t.Fatal(b.name, "not at home")
	}
}

func (b *bench) tile(name string) *tile {
	for _, t := range b.home.tiles {
		if t.name == name {
			return t
		}
	}
	panic(name)
}

func (b *bench) status(name string) string { return string(b.tile(name).status.text) }

func TestStateStays(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		b.shot("home")

		calc := open[*calculator.Page](b, "Calculator")
		for _, k := range "12+30" {
			b.home.Type(k)
		}
		b.step()
		b.shot("calculator")
		b.back()

		game := open[*minesweeper.Page](b, "Minesweeper")
		b.tapAt(b.W/2, b.H/2)
		b.wait(10 * time.Second)
		b.shot("minesweeper")
		clock := game.Clock()
		if clock != "0:10" {
			t.Error(b.name, "clock", clock)
		}
		b.back()
		b.wait(time.Minute)

		watch := open[*timer.Page](b, "Timer")
		b.button("Start")
		b.shot("timer")
		b.back()
		b.wait(30 * time.Second)
		if s := b.status("Timer"); s != "4:30 left" && s != "4:29 left" {
			t.Errorf("%s: the tile says %q", b.name, s)
		}
		b.shot("home-timer")

		if open[*calculator.Page](b, "Calculator") != calc {
			t.Error("another calculator")
		}
		for _, k := range "\b5\n" { // 12 + 35
			b.home.Type(k)
		}
		if s := calc.Number(); s != "47" {
			t.Error(b.name, "calculator", s)
		}
		b.back()

		// This page was dropped, and the game comes from what it has saved.
		again := open[*minesweeper.Page](b, "Minesweeper")
		if again == game || again.Clock() != clock && again.Clock() != "0:11" {
			t.Error(b.name, "the clock went on, or the page was kept:", again.Clock())
		}
		game = again
		b.wait(5 * time.Second)
		if c := game.Clock(); c != "0:15" && c != "0:16" {
			t.Error(b.name, "the clock doesn't go on:", c)
		}
		b.back()

		if open[*timer.Page](b, "Timer") != watch {
			t.Error("another timer")
		}
		b.button("Pause")
		b.back()
		if s := b.status("Timer"); len(s) != len("4:10 paused") {
			t.Errorf("%s: the tile says %q", b.name, s)
		}
	}
}

// TestAlarm lets the timer end at home and in Minesweeper.
func TestAlarm(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		page := open[*timer.Page](b, "Timer")
		b.button("1 min")
		b.wait(time.Second)
		b.button("Start")
		b.back()
		game := open[*minesweeper.Page](b, "Minesweeper")
		b.tapAt(b.W/2, b.H/2)
		b.wait(time.Minute)
		clock := game.Clock()
		if !page.Ringing() || !b.app.CanPop() {
			t.Fatal(b.name, "no alarm")
		}
		b.shot("alarm")
		b.wait(time.Minute)
		b.tapAt(b.W/2, b.H/2)
		if page.Ringing() || b.home.open == nil || b.home.open.name != "Minesweeper" {
			t.Fatal(b.name, "not back in the game")
		}
		// It may be just about to be a second later.
		if clock > "1:00" || game.Clock() > "1:01" {
			t.Error(b.name, "the clock went on below the alarm:", clock, game.Clock())
		}
		b.wait(3 * time.Second)
		if game.Clock() == clock {
			t.Error(b.name, "the clock stands still")
		}

		// The same above a dialog, which stays.
		page.StartTimer(5 * time.Second)
		b.tap(find(b.home.open.page, func(w *tw.TextButton) bool { return w.Label == "Medium" }))
		b.wait(6 * time.Second)
		b.shot("alarm-dialog")
		b.tapAt(b.W/2, b.H/2)
		if !b.app.CanPop() || page.Ringing() {
			t.Error(b.name, "the dialog has gone")
		}
		b.shot("dialog")
		b.tapAt(5, b.H/2) // next to it, closes it
		b.back()

		page.StartTimer(5 * time.Second)
		b.wait(6 * time.Second)
		b.tapAt(b.W/2, b.H/2)
		if b.app.CanPop() || page.Ringing() || b.status("Timer") != "" {
			t.Errorf("%s: not at home: %q", b.name, b.status("Timer"))
		}
	}
}

// TestTheme changes it at home and in each app, and looks at all of them.
func TestTheme(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		dark := false
		check := func(where string) {
			t.Helper()
			want := look.Light.Colors.Surface
			if dark {
				want = look.Dark.Colors.Surface
			}
			// Above the bottom edge no page has anything but its background.
			if got := b.Pixels()[(b.H-1)*b.W]; got != want.Pixel() {
				t.Errorf("%s, %s: the wrong colour", b.name, where)
			}
			if b.app.Theme().Colors.Surface != want {
				t.Errorf("%s, %s: the wrong theme", b.name, where)
			}
		}
		b.tap(find[*look.ThemeButton](b.home, nil))
		dark = true
		check("home")
		b.shot("dark")
		for _, tile := range b.home.tiles {
			b.tap(tile)
			check(tile.name)
			b.shot("dark-" + tile.name)
			if button := find[*look.ThemeButton](tile.page, nil); button != nil {
				b.tap(button)
			} else { // Settings has a switch
				b.tap(find[*tw.Switch](tile.page, nil))
			}
			dark = !dark
			check(tile.name + " after a change")
			b.back()
			check("home after " + tile.name)
		}
	}
}

// TestOpenOften opens and leaves apps 1000 times. A few KB more are what the
// games have saved; a leak would be more than 16 bytes each time. It does the
// same before it measures, because the heap grows by up to 30 KB at first and
// then stays about the same.
func TestOpenOften(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		round := func(n int) {
			tile := b.home.tiles[n%len(b.home.tiles)]
			b.tap(tile)
			if tile.name == "Minesweeper" && n%2 == 0 { // a dialog has a layer, too
				b.tap(find(tile.page, func(w *tw.TextButton) bool { return w.Label == "Medium" }))
				b.tapAt(5, b.H/2)
			}
			if tile.name == "Timer" { // and a list
				tabs := find[*look.Choice](tile.page, nil)
				at := tabs.Bounds()
				b.tapAt(at.X1-20, (at.Y0+at.Y1)/2)
				b.tapAt(at.X0+20, (at.Y0+at.Y1)/2)
			}
			b.back()
		}
		heap := func() uint64 {
			var m runtime.MemStats
			runtime.GC()
			runtime.GC()
			runtime.ReadMemStats(&m)
			return m.HeapAlloc
		}
		for n := range 1000 {
			round(n)
		}
		layers, before := b.layers, heap()
		for n := range 1000 {
			round(n)
		}
		after := heap()
		t.Logf("%s: %d layers with %d KB, heap %d before, %d after", b.name, b.layers, b.pixels*2/1024, before, after)
		if b.layers != layers {
			t.Errorf("%s: %d layers, and then %d", b.name, layers, b.layers)
		}
		if after > before+16*1000 {
			t.Errorf("%s: the heap grew from %d to %d", b.name, before, after)
		}
	}
}

func TestIdleAndLive(t *testing.T) {
	b := start(t, 0)
	open[*timer.Page](b, "Timer")
	b.back()
	shown := b.Shown
	if n := testing.AllocsPerRun(100, b.step); n != 0 || b.Shown != shown {
		t.Errorf("idle: %v allocations, %d frames", n, b.Shown-shown)
	}

	// The line on the tile changes once a second, and only that is painted.
	open[*timer.Page](b, "Timer").StartTimer(time.Hour)
	b.back()
	b.wait(time.Second)
	frames, pixels := b.app.Stats.Frames, b.app.Stats.Pixels
	if n := testing.AllocsPerRun(625, b.step); n != 0 { // 10 s
		t.Errorf("live: %v allocations", n)
	}
	frames, pixels = b.app.Stats.Frames-frames, b.app.Stats.Pixels-pixels
	line := b.tile("Timer").status.Size()
	if frames < 9 || frames > 11 || pixels > 2*frames*line.W*line.H {
		t.Errorf("live: %d pixels in %d frames, the line is %v", pixels, frames, line)
	}
}

// TestSlideAway puts a finger on a tile and takes it off next to it.
func TestSlideAway(t *testing.T) {
	b := start(t, 0)
	at := b.app.OnScreen(b.home.tiles[0])
	b.X, b.Y, b.Down = at.X0+20, at.Y0+20, true
	b.wait(100 * time.Millisecond)
	if !b.home.tiles[0].pressed {
		t.Error("doesn't look pressed")
	}
	b.X = at.X1 + 30
	b.wait(100 * time.Millisecond)
	b.Down = false
	b.wait(100 * time.Millisecond)
	if b.home.open != nil || b.home.tiles[0].pressed {
		t.Error("opened anyway")
	}
}

// TestMoreApps has room for 8, by scrolling.
func TestMoreApps(t *testing.T) {
	many := append(append(append([]entry{}, apps...), apps...), apps[:2]...)
	b := &bench{Screen: widgettest.NewScreen(320, 480), t: t, home: build(many), name: "320"}
	b.Density = &tw.Compact
	b.app = tw.NewApp(b, b, b.home)
	b.app.Clock = func() time.Time { return b.now }
	b.app.SetTheme(&look.Light)
	b.wait(100 * time.Millisecond)
	find[*tw.SingleChildScrollView](b.home, nil).ScrollTo(10000)
	b.wait(2 * time.Second)
	b.shot("many")
	b.tap(b.home.tiles[7])
	if b.home.open != b.home.tiles[7] {
		t.Error("the last one didn't open")
	}
}

// TestPagesGo checks that nothing holds on to the page of an app that was
// closed, if the launcher drops it.
func TestPagesGo(t *testing.T) {
	b := start(t, 0)
	for _, tile := range b.home.tiles {
		if tile.life != saved {
			continue
		}
		b.tap(tile)
		b.wait(time.Second)
		page := weak.Make(tile.page)
		b.back()
		b.wait(time.Second)
		if tile.page != nil {
			t.Error(tile.name, "wasn't dropped")
		}
		runtime.GC()
		runtime.GC()
		if page.Value() != nil {
			t.Error("something still has the page of", tile.name)
		}
	}
}

// TestIdleTimerGoes: the timer's page is large, so it is only kept while it has
// something to do.
func TestIdleTimerGoes(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		page := open[*timer.Page](b, "Timer")
		b.back()
		b.wait(100 * time.Millisecond)
		if b.tile("Timer").page != nil {
			t.Error(b.name, "an idle timer was kept")
		}
		page = open[*timer.Page](b, "Timer")
		page.StartTimer(20 * time.Second)
		b.back()
		b.wait(10 * time.Second)
		if b.tile("Timer").page == nil {
			t.Fatal(b.name, "a running timer was dropped")
		}
		b.wait(11 * time.Second)
		if !page.Ringing() {
			t.Fatal(b.name, "no alarm")
		}
		b.wait(time.Second)
		b.tapAt(b.W/2, b.H/2)
		b.wait(100 * time.Millisecond)
		if b.tile("Timer").page != nil {
			t.Error(b.name, "kept after the alarm")
		}
	}
}
