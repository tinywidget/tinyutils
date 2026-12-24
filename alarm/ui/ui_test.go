package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/widgettest"

	"tinyutils/clock"
	"tinyutils/keep"
	"tinyutils/look"
	"tinyutils/prefs"
)

var screens = []struct {
	name  string
	w, h  int
	sizes *tw.Sizes
}{{"480", 480, 800, &tw.Regular}, {"320", 320, 480, &tw.Compact}}

type bell struct {
	on     bool
	starts int
}

func (b *bell) Start() { b.on = true; b.starts++ }
func (b *bell) Stop()  { b.on = false }

type bench struct {
	*widgettest.Screen
	t    *testing.T
	name string
	page *Page
	app  *tw.App
	now  time.Time
	bell bell
}

// start shows the page at 06:58 on Wednesday, 2026-12-23, in UTC.
func start(t *testing.T, i int, saved []byte) *bench {
	s := screens[i]
	keep.Use(&keep.Memory{})
	if saved != nil {
		keep.Save(keep.Alarms, saved)
	}
	prefs.Now = prefs.Prefs{}
	b := &bench{Screen: widgettest.NewScreen(s.w, s.h), t: t, name: s.name}
	b.Density = s.sizes
	b.now = time.Date(2026, 12, 23, 6, 58, 0, 0, time.UTC)
	clock.Mono = func() time.Time { return b.now }
	clock.SetZone(clock.ZoneNamed("UTC"))
	clock.Set(b.now)
	t.Cleanup(func() { clock.Mono = time.Now; clock.Forget(); clock.SetZone(-1) })
	b.page = New(&b.bell)
	b.app = tw.NewApp(b, b, b.page)
	b.app.Clock = clock.Mono
	b.app.SetTheme(&look.Light)
	b.wait(time.Second)
	return b
}

func (b *bench) step() {
	b.now = b.now.Add(16 * time.Millisecond)
	if _, err := b.app.Step(); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) wait(d time.Duration) {
	for end := b.now.Add(d); b.now.Before(end); {
		b.step()
	}
}

func (b *bench) tapAt(x, y int) {
	b.X, b.Y, b.Down = x, y, true
	b.step()
	b.Down = false
	b.wait(500 * time.Millisecond)
}

func (b *bench) tap(w tw.Widget) {
	b.t.Helper()
	if w == nil || w.Base().App() == nil {
		b.t.Fatalf("%s: not on the screen: %T", b.name, w)
	}
	at := b.app.OnScreen(w)
	b.tapAt((at.X0+at.X1)/2, (at.Y0+at.Y1)/2)
}

func (b *bench) shot(name string) {
	if dir := os.Getenv("SHOTS"); dir != "" {
		if err := b.SavePNG(filepath.Join(dir, "alarm-"+b.name+"-"+name+".png")); err != nil {
			b.t.Fatal(err)
		}
	}
}

// button taps the lowest button of the page.
func (b *bench) button() { b.tapAt(b.W/2, b.H-b.app.Theme().Px(40)) }

func TestAddAndRing(t *testing.T) {
	for i := range screens {
		b := start(t, i, nil)
		b.shot("empty")
		b.button() // Add an alarm: it says 7:00
		b.shot("edit")
		b.button() // Save
		if len(b.page.set.Alarms) != 1 || b.page.next.Get() != "Next: today at 07:00, in 2 min" {
			t.Fatal(b.name, b.page.set.Alarms, b.page.next.Get())
		}
		b.wait(4 * time.Second)
		b.shot("one")
		b.wait(110 * time.Second)
		if b.page.Ringing() {
			t.Fatal(b.name, "too early")
		}
		b.wait(6 * time.Second)
		if !b.page.Ringing() || !b.bell.on {
			t.Fatal(b.name, "doesn't ring")
		}
		b.shot("ring")
		b.wait(500 * time.Millisecond)
		b.shot("ring-2")

		b.tap(b.page.ring.snooze)
		if b.page.Ringing() || b.bell.on || !strings.HasPrefix(b.page.next.Get(), "Rings again at 07:05") {
			t.Error(b.name, "snooze:", b.page.next.Get())
		}
		b.wait(snoozeTime)
		if !b.page.Ringing() || !b.bell.on {
			t.Error(b.name, "doesn't ring again")
		}
		b.wait(time.Second)
		b.tap(b.page.ring.stop)
		if b.page.Ringing() || b.bell.on || b.page.set.Alarms[0].On || b.page.next.Get() != "No alarm is on" {
			t.Error(b.name, "after Stop:", b.page.next.Get())
		}
		b.wait(10 * time.Minute)
		if b.bell.starts != 2 {
			t.Error(b.name, "rang", b.bell.starts)
		}
		keep.Flush()
		if p := New(); len(p.set.Alarms) != 1 || p.set.Alarms[0].On {
			t.Error(b.name, "after a restart:", p.set.Alarms)
		}
	}
}

func TestDaysAndDelete(t *testing.T) {
	for i := range screens {
		b := start(t, i, []byte{1, 7, 30, 0b0111110, 1, 6, 15, 0, 0, 9, 0, 0b1000001, 1})
		b.shot("list")
		b.tap(b.page.list.Item(1))
		b.shot("change")
		w := b.page.week
		at := b.app.OnScreen(w)
		b.tapAt(at.X0+w.Size().W*13/14, (at.Y0+at.Y1)/2) // Sunday
		b.button()
		if a := b.page.set.Alarms[1]; a.Days != 0b0111111 {
			t.Errorf("%s: %07b", b.name, a.Days)
		}
		b.wait(5 * time.Second)
		if b.page.list.Item(1).(*row).Subtitle != "Mon, Tue, Wed, Thu, Fri, Sun" {
			t.Error(b.name, b.page.list.Item(1).(*row).Subtitle)
		}
		b.tap(b.page.list.Item(0).(*row).Trailing) // turn the first one on
		if !b.page.set.Alarms[0].On {
			t.Error(b.name, "the switch does nothing")
		}
		b.tap(b.page.list.Item(0))
		b.tapAt(b.W-b.app.Theme().Px(50), b.app.Theme().AppBarHeight/2) // Delete
		if len(b.page.set.Alarms) != 2 || b.page.set.Alarms[0].Hour != 7 {
			t.Error(b.name, "after deleting:", b.page.set.Alarms)
		}
	}
}

func TestUnknownTime(t *testing.T) {
	b := start(t, 1, []byte{1, 7, 0, 0, 1})
	clock.Forget()
	b.wait(2 * time.Minute)
	b.shot("unknown")
	b.wait(5 * time.Minute)
	if b.page.Ringing() {
		t.Error("rings without knowing the time")
	}
}

func TestSoundEnds(t *testing.T) {
	b := start(t, 0, []byte{1, 6, 59, 0, 1})
	b.wait(2 * time.Minute)
	if !b.bell.on {
		t.Fatal("no sound")
	}
	b.wait(soundTime)
	if b.bell.on || !b.page.Ringing() {
		t.Error("it goes on for ever")
	}
}

func TestIdle(t *testing.T) {
	b := start(t, 0, []byte{1, 8, 0, 127, 1})
	b.wait(5 * time.Second)
	shown := b.Shown
	if n := testing.AllocsPerRun(200, b.step); n != 0 || b.Shown != shown {
		t.Errorf("%v allocations a frame, %d frames drawn", n, b.Shown-shown)
	}
}
