package ui

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/widgettest"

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

// bell is a signal that only counts.
type bell struct{ started, stopped int }

func (b *bell) Start() { b.started++ }
func (b *bell) Stop()  { b.stopped++ }

func start(t *testing.T, i int, signals ...Signal) *bench {
	s := screens[i]
	b := &bench{Screen: widgettest.NewScreen(s.w, s.h), t: t, page: New(signals...), name: s.name}
	b.Density = s.sizes
	b.app = b.Start(b.page)
	b.app.SetTheme(&look.Light)
	b.step()
	return b
}

func (b *bench) step() { b.Wait(1) }

// shot saves the screen as a picture if SHOTS names a folder.
func (b *bench) shot(name string) {
	if dir := os.Getenv("SHOTS"); dir != "" {
		if err := b.SavePNG(filepath.Join(dir, "timer-"+b.name+"-"+name+".png")); err != nil {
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

// tap taps the button with a label.
func (b *bench) tap(label string) {
	b.t.Helper()
	w := find(b.page, func(w tw.Widget) bool {
		switch w := w.(type) {
		case *look.SoftButton:
			return w.Label == label
		case *tw.FilledButton:
			return w.Label == label
		case *look.ThemeButton:
			return label == "theme"
		}
		return false
	})
	if w == nil {
		b.t.Fatal("no button", label)
	}
	b.Tap(w)
	b.step()
}

func (b *bench) tab(i int) {
	at := b.page.tabs.Bounds()
	b.TapAt(at.X0+at.W()*(2*i+1)/4, (at.Y0+at.Y1)/2)
	b.step()
}

func (b *bench) want(r *readout, text string) {
	b.t.Helper()
	if string(r.text) != text {
		b.t.Errorf("%s: %s, want %s", b.name, r.text, text)
	}
}

func TestCountDown(t *testing.T) {
	for i := range screens {
		b := start(t, i, &bell{})
		p := &b.page.timer
		b.shot("set")
		b.tap("10 min")
		b.Wait(time.Second)
		if p.chosen() != 10*time.Minute || p.wheels[1].Turning() {
			t.Error(p.chosen(), p.wheels[1].Turning())
		}
		b.tap("1 min")
		b.tap("Start") // while the wheel turns
		b.want(&p.left, "1:00")
		b.Wait(20 * time.Second)
		b.want(&p.left, "0:40")
		b.shot("running")

		b.tap("Pause")
		b.Wait(time.Minute)
		b.want(&p.left, "0:40")
		b.shot("paused")
		b.tap("Resume")
		b.tab(1)
		b.Wait(20 * time.Second)
		b.tab(0)
		b.want(&p.left, "0:20")
		b.tap("theme")
		b.shot("dark")
		b.tap("Cancel")
		if p.Set() || !p.setting.Get() {
			t.Error("still there")
		}
		b.shot("dark-set")

		// The longest there is.
		b.page.timer.Start(b.page.now(), 23*time.Hour+59*time.Minute+59*time.Second)
		p.refresh()
		b.Wait(100 * time.Millisecond)
		b.shot("long")
		if w, most := p.left.Size().W, b.W*3/4; w > most {
			t.Errorf("%s: %d wide, more than %d", b.name, w, most)
		}
	}
}

func TestAlarm(t *testing.T) {
	for i := range screens {
		var sound bell
		b := start(t, i, &sound)
		p := b.page
		b.tap("1 min")
		b.tap("Start")
		b.tab(1) // it has to be seen there, too
		b.Wait(59 * time.Second)
		if p.alarm.up || sound.started != 0 {
			t.Fatal("too early")
		}
		b.Wait(1300 * time.Millisecond) // and for the page to slide in
		if !p.alarm.up || sound.started != 1 {
			t.Fatal("no alarm")
		}
		b.TapAt(b.W/2, b.H/2) // too soon to be meant
		b.shot("alarm")
		first := b.Pixels()[0]
		b.Wait(flashTime)
		if b.Pixels()[0] == first {
			t.Error("it doesn't flash")
		}
		b.shot("alarm-2")
		b.Wait(75 * time.Second)
		if s := string(p.alarm.text); s != "1:15" && s != "1:16" {
			t.Error("ended", s, "ago")
		}
		if sound != (bell{1, 0}) {
			t.Error(sound)
		}
		b.TapAt(b.W/2, b.H-9)
		b.Wait(400 * time.Millisecond) // it slides away
		if p.alarm.up || sound != (bell{1, 1}) || p.timer.Set() {
			t.Error("still ringing", sound)
		}
		if !p.onWatch.Get() {
			t.Error("not back where it was")
		}

		// Once more.
		b.tab(0)
		b.tap("Start")
		b.Wait(61 * time.Second)
		if !p.alarm.up || sound.started != 2 || string(p.alarm.text) != "0:00" && string(p.alarm.text) != "0:01" {
			t.Errorf("the second alarm: %v, %s", sound, p.alarm.text)
		}
	}
}

// TestEscape closes the alarm with a PC's Escape key, which goes past its taps.
func TestEscape(t *testing.T) {
	var sound bell
	b := start(t, 0, &sound)
	b.tap("1 min")
	b.tap("Start")
	b.Wait(61 * time.Second)
	b.app.Press(tw.KeyEscape)
	b.Wait(time.Second)
	if sound != (bell{1, 1}) || b.page.timer.Set() || b.app.CanPop() {
		t.Error("still ringing", sound)
	}
}

func TestWheels(t *testing.T) {
	b := start(t, 0)
	p := &b.page.timer
	settle := func() { b.Wait(2 * time.Second) }
	at := p.wheels[2].Bounds()
	x, row := (at.X0+at.X1)/2, p.wheels[2].Size().H/3

	b.TapAt(x, at.Y1-9) // the next number
	settle()
	b.TapAt(x, at.Y1-9)
	settle()
	if v := p.wheels[2].Value(); v != 2 {
		t.Error("after two taps", v)
	}
	b.TapAt(x, at.Y0+9)
	settle()
	b.TapAt(x, (at.Y0+at.Y1)/2) // the middle does nothing
	settle()
	if v := p.wheels[2].Value(); v != 1 {
		t.Error("after a tap above", v)
	}

	// Two rows down, slowly, goes past 0.
	drag := func(rows, steps int) {
		b.X, b.Y, b.Down = x, at.Y0+row, true
		b.step()
		for i := range steps {
			b.Y = at.Y0 + row + rows*row*(i+1)/steps
			b.step()
		}
	}
	drag(2, 40)
	b.shot("turning")
	b.Wait(200 * time.Millisecond)
	b.Down = false
	settle()
	if v := p.wheels[2].Value(); v != 59 || p.wheels[2].Turning() {
		t.Error("after a slow drag", v, p.wheels[2].Turning())
	}

	drag(1, 4) // and quickly
	b.Down = false
	settle()
	if v := p.wheels[2].Value(); v > 57 || v < 45 {
		t.Error("after a quick one", v)
	}

	// Nothing to start from 0:00:00.
	for i := range p.wheels {
		p.wheels[i].TurnTo(0, b.page.now())
	}
	settle()
	b.shot("zero")
	b.tap("Start")
	if p.Set() || p.start.OnPressed != nil {
		t.Error("a timer of nothing")
	}
	b.TapAt(x, at.Y1-9)
	settle()
	b.tap("Start")
	b.want(&p.left, "0:01")
}

func TestStopwatch(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		p := &b.page.watch
		b.tab(1)
		b.shot("watch-0")
		b.tap("Lap") // turned off
		b.tap("Start")
		for range 12 {
			b.Wait(7 * time.Second)
			b.tap("Lap")
		}
		if p.Laps() != 12 || p.laps.Item(0) == nil || string(p.laps.Item(0).(*lapRow).name) != "Lap 12" {
			t.Error(p.Laps(), "laps")
		}
		b.shot("watch")
		b.tab(0)
		b.Wait(time.Minute)
		b.tab(1)
		b.tap("Stop")
		stopped := string(p.time.text)
		if stopped < "2:24" || stopped > "2:26" {
			t.Error(stopped)
		}
		b.Wait(time.Minute)
		b.want(&p.time, stopped)
		b.tap("theme")
		b.shot("watch-dark")
		b.tap("Resume")
		b.Wait(time.Second)
		if s := string(p.time.text); s < "2:25" || s > "2:27" {
			t.Error(s)
		}
		b.tap("Stop")
		b.tap("Reset")
		b.want(&p.time, "0:00.00")
		if p.laps.ItemCount != 0 {
			t.Error("laps left")
		}

		p.Start(b.page.now().Add(-23 * time.Hour))
		p.refresh()
		b.page.wake()
		b.step()
		b.step()
		b.shot("watch-long")
		if w := p.time.Size().W; w > b.W-2*b.app.Theme().Px(8) {
			t.Errorf("%s: %d wide", b.name, w)
		}
	}
}

func TestFewPixelsAndMemory(t *testing.T) {
	b := start(t, 0)
	b.Wait(time.Second)
	idle := func(what string) {
		t.Helper()
		b.Wait(time.Second)
		shown := b.Shown
		if n := testing.AllocsPerRun(100, b.step); n != 0 || b.Shown != shown {
			t.Errorf("%s: %v allocations a frame, %d frames drawn", what, n, b.Shown-shown)
		}
	}
	running := func(what string, most int) {
		t.Helper()
		b.Wait(100 * time.Millisecond)
		frames, pixels := b.app.Stats.Frames, b.app.Stats.Pixels
		if n := testing.AllocsPerRun(200, b.step); n != 0 {
			t.Errorf("%s: %v allocations a frame", what, n)
		}
		frames, pixels = b.app.Stats.Frames-frames, b.app.Stats.Pixels-pixels
		if frames == 0 || pixels/frames > most {
			t.Errorf("%s: %d pixels in %d frames", what, pixels, frames)
		}
	}
	idle("wheels")
	b.tap("1 min")
	b.Wait(time.Second)
	b.tap("Start")
	b.Wait(time.Second)
	digits := b.page.timer.left.Size()
	running("timer", 2*digits.W*digits.H)
	b.tap("Pause")
	idle("paused")
	b.tap("Cancel")

	b.tab(1)
	idle("stopwatch")
	b.tap("Start")
	b.tap("Lap")
	b.Wait(time.Second)
	digits = b.page.watch.time.Size()
	running("stopwatch", 2*digits.W*digits.H)
	b.tap("Stop")
	idle("stopped")
}
