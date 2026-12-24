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
	"tinyutils/wifi"
)

var screens = []struct {
	name  string
	w, h  int
	sizes *tw.Sizes
}{{"480", 480, 800, &tw.Regular}, {"320", 320, 480, &tw.Compact}}

type bench struct {
	*widgettest.Screen
	t     *testing.T
	name  string
	page  *Page
	app   *tw.App
	radio *wifi.Fake
}

func start(t *testing.T, i int, online bool) *bench {
	s := screens[i]
	keep.Use(&keep.Memory{})
	prefs.Load()
	clock.Forget()
	b := &bench{Screen: widgettest.NewScreen(s.w, s.h), t: t, name: s.name}
	b.Density = s.sizes
	wifi.Board = &wifi.Keeper{}
	if online {
		b.radio = &wifi.Fake{}
		wifi.Board.Radio = b.radio
		wifi.Board.Post = func(f func()) { b.app.Post(f) }
		wifi.Board.Fetch = func() (time.Duration, error) {
			return time.Date(2026, 12, 24, 4, 30, 0, 0, time.UTC).Sub(clock.Mono()), nil
		}
		wifi.Board.Start()
		go wifi.Board.Work()
	}
	look.OnTheme = func(dark bool) { prefs.Now.Dark = dark; prefs.Save() }
	b.page = New()
	b.app = b.Start(b.page)
	b.app.SetTheme(&look.Light)
	b.settle()
	t.Cleanup(func() { wifi.Board = &wifi.Keeper{}; clock.Forget(); look.OnTheme = func(bool) {} })
	return b
}

// settle also lets the radio's goroutine finish.
func (b *bench) settle() {
	for range 5 {
		b.Wait(100 * time.Millisecond)
		time.Sleep(2 * time.Millisecond)
	}
}

func (b *bench) shot(name string) {
	if dir := os.Getenv("SHOTS"); dir != "" {
		if err := b.SavePNG(filepath.Join(dir, "settings-"+b.name+"-"+name+".png")); err != nil {
			b.t.Fatal(err)
		}
	}
}

// find returns the first widget below w for which ok is true.
func find[W tw.Widget](w tw.Widget, ok func(W) bool) (found W) {
	if f, is := w.(W); is && ok(f) {
		return f
	}
	if v, is := w.(*tw.SingleChildScrollView); is { // it doesn't tell
		return find(v.Child, ok)
	}
	for i := range w.ChildCount() {
		if f := find(w.ChildAt(i), ok); tw.Widget(f) != tw.Widget(found) {
			return f
		}
	}
	return
}

func (b *bench) tapRow(r *tw.ListTile) {
	b.t.Helper()
	b.Tap(r)
	b.settle()
}

func TestTheme(t *testing.T) {
	for i := range screens {
		b := start(t, i, true)
		b.shot("light")
		sw := find(b.page, func(*tw.Switch) bool { return true })
		b.Tap(sw)
		b.settle()
		b.shot("dark")
		keep.Flush()
		prefs.Now = prefs.Prefs{}
		prefs.Load()
		if !look.IsDark(b.app.Theme()) || !prefs.Now.Dark {
			t.Error(b.name, "not dark, or forgotten")
		}
		b.tapRow(find(b.page, func(l *tw.ListTile) bool { return l.Title == "Dark theme" }))
		if look.IsDark(b.app.Theme()) || prefs.Now.Dark || b.page.dark.Get() {
			t.Error(b.name, "a tap on the row does nothing")
		}
	}
}

func TestJoinAndForget(t *testing.T) {
	for i := range screens {
		b := start(t, i, true)
		b.tapRow(&b.page.wireless)
		w := b.page.wifi
		if w == nil || len(w.networks) != 4 || w.networks[0].SSID != "Living room" {
			t.Fatal(b.name, "networks:", w)
		}
		b.shot("networks")
		b.Tap(w.list.Item(0))
		b.settle()
		b.shot("password")
		b.typed("wrong one")
		if !strings.Contains(b.page.wireless.Subtitle, "Not connected") {
			t.Error(b.name, b.page.wireless.Subtitle)
		}
		b.shot("wrong")
		b.typed("password")
		if b.page.wireless.Subtitle != "Living room" || w.header.Subtitle != "Living room" {
			t.Error(b.name, b.page.wireless.Subtitle, w.header.Subtitle)
		}
		b.shot("connected")
		wifi.Board.Tick(time.Now())
		b.settle()
		if !strings.HasPrefix(b.page.at.Subtitle, "04:30 in UTC") {
			t.Error(b.name, b.page.at.Subtitle)
		}
		keep.Flush()
		prefs.Load()
		if prefs.Now.SSID != "Living room" || prefs.Now.Password != "password" {
			t.Error(b.name, "not saved")
		}

		b.Tap(&w.forget)
		b.settle()
		b.shot("forget")
		// "Forget" is at the bottom right of the dialog.
		for y := b.H / 2; y < b.H && prefs.Now.SSID != ""; y += 10 {
			b.TapAt(b.W-b.W/5, y)
			b.settle()
		}
		if prefs.Load(); prefs.Now.SSID != "" || w.header.Subtitle != "Not connected" {
			t.Error(b.name, "not forgotten:", prefs.Now.SSID, w.header.Subtitle)
		}
	}
}

// typed replaces the password in the open page, and presses Enter.
func (b *bench) typed(password string) {
	b.t.Helper()
	b.passwordField().Focus()
	b.settle()
	for range 20 {
		b.app.Press(tw.KeyBackspace)
	}
	b.app.Type(password)
	b.app.Press(tw.KeyEnter)
	b.settle()
	b.settle()
}

func (b *bench) passwordField() *tw.TextField {
	return b.page.wifi.field
}

func TestZoneAndTime(t *testing.T) {
	for i := range screens {
		b := start(t, i, false)
		b.shot("no-wifi")
		b.tapRow(&b.page.wireless)
		if b.app.CanPop() {
			t.Error(b.name, "opened a page for Wi-Fi without a radio")
		}
		b.Wait(5 * time.Second)
		b.tapRow(&b.page.zone)
		b.shot("zones")
		b.TapAt(b.W/2, b.app.Theme().AppBarHeight+b.app.Theme().TileHeight*9/2)
		b.settle()
		if prefs.Now.Zone != "Denver" || b.page.zone.Subtitle != "Denver" || b.app.CanPop() {
			t.Error(b.name, "zone", prefs.Now.Zone, b.page.zone.Subtitle)
		}
		b.tapRow(&b.page.at)
		b.shot("time")
	}
}

func TestIdle(t *testing.T) {
	b := start(t, 0, true)
	b.settle()
	shown := b.Shown
	if n := testing.AllocsPerRun(100, func() { b.Wait(16 * time.Millisecond) }); n != 0 || b.Shown != shown {
		t.Errorf("%v allocations a frame, %d frames drawn", n, b.Shown-shown)
	}
}
