package ui

import (
	"os"
	"path/filepath"
	"testing"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/widgettest"

	"tinyutils/look"
)

// screens are the sizes of screen that the app is for.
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
	pad  *keypad
	name string
}

func start(t *testing.T, i int) *bench {
	b := &bench{Screen: widgettest.NewScreen(screens[i].w, screens[i].h), t: t, page: New(), name: screens[i].name}
	b.Density = screens[i].sizes
	b.app = b.Start(b.page)
	b.app.SetTheme(&look.Light)
	b.step()
	b.pad = find[*keypad](b.page)
	return b
}

func (b *bench) step() { b.Wait(1) }

// find returns the widget of type W in w.
func find[W tw.Widget](w tw.Widget) (found W) {
	if f, ok := w.(W); ok {
		return f
	}
	for i := range w.ChildCount() {
		if f := find[W](w.ChildAt(i)); tw.Widget(f) != tw.Widget(found) {
			return f
		}
	}
	return
}

func (b *bench) key(label string) *key {
	for i := range b.pad.keys {
		if k := &b.pad.keys[i]; k.label == label {
			return k
		}
	}
	b.t.Fatal("no key", label)
	return nil
}

// tap taps the key for each character; "b" is Backspace.
func (b *bench) tap(keys string) {
	for _, r := range keys {
		s := string(r)
		if s == "b" {
			s = ""
		}
		b.Tap(b.key(s))
	}
}

func (b *bench) want(expression, number string) {
	b.t.Helper()
	if d := &b.page.display; d.expression != expression || d.number != number {
		b.t.Errorf("%s: %q, %q; want %q, %q", b.name, d.expression, d.number, expression, number)
	}
}

// shot saves the screen as a picture if SHOTS names a folder.
func (b *bench) shot(name string) {
	if dir := os.Getenv("SHOTS"); dir != "" {
		if err := b.SavePNG(filepath.Join(dir, "calc-"+b.name+"-"+name+".png")); err != nil {
			b.t.Fatal(err)
		}
	}
}

func TestTaps(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		b.want("", "0")
		b.tap("1250.5×3+")
		b.want("1,250.5 × 3 + ", "3,751.5")
		b.tap("48")
		b.shot("light")
		b.tap("bb7=")
		b.want("1,250.5 × 3 + 7 =", "3,758.5")
		b.tap("C200–15%=")
		b.want("200 – 15% =", "170")
		b.tap("±")
		b.want("", "–170")

		b.Tap(find[*look.ThemeButton](b.page))
		if b.app.Theme().Colors != look.Dark.Colors {
			t.Error("still light")
		}
		b.tap("C123456789×987654321=")
		b.want("123,456,789 × 987,654,321 =", "1.21932631113e17")
		b.shot("dark-long")
		b.tap("C1÷3+0.1–0.25×8+12345–")
		b.shot("dark-chain")
		b.tap("C8÷0=")
		b.want("8 ÷ 0", "Can't divide by zero")
		b.shot("dark-error")
		b.Tap(find[*look.ThemeButton](b.page))
		b.tap("C999999999999±×0.001234567891=")
		b.shot("light-long")
	}
}

// TestNumbersFit tries the widest numbers there are.
func TestNumbersFit(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		w := b.page.display.Size().W - 2*b.app.Theme().Px(6)
		for _, s := range []string{"–888,888,888,888", "–8.88888888888e–88", "–0.000888888888888", "–88,888,888,888.8%", "–0.888888888888%"} {
			if f := numberFont(b.app.Theme().Fonts[tw.DisplayLarge], s, w); f.Width(s) > w {
				t.Errorf("%s: %s is %d wide, of %d", b.name, s, f.Width(s), w)
			}
		}
	}
}

// TestFastFingers puts a second finger down before the first lifts, which the
// touchscreen reports as one that jumps.
func TestFastFingers(t *testing.T) {
	b := start(t, 0)
	for _, label := range []string{"1", "2", "3", "9"} {
		at := b.key(label).Bounds()
		b.X, b.Y, b.Down = (at.X0+at.X1)/2, (at.Y0+at.Y1)/2, true
		b.step()
		b.X += 3 // a finger is never quite still
		b.step()
	}
	b.shot("pressed")
	b.Down = false
	b.step()
	b.want("", "1,239")
	for i := range b.pad.keys {
		if b.pad.keys[i].pressed {
			t.Error("still pressed:", b.pad.keys[i].label)
		}
	}
}

func TestFewPixelsAndMemory(t *testing.T) {
	b := start(t, 0)
	b.step()
	b.step()
	shown := b.Shown
	if n := testing.AllocsPerRun(100, b.step); n != 0 || b.Shown != shown {
		t.Errorf("idle: %v allocations a frame, %d frames drawn", n, b.Shown-shown)
	}
	five, clear := b.key("5"), b.key("C")
	if n := testing.AllocsPerRun(100, func() { b.Tap(five); b.Tap(clear) }); n > 6 {
		t.Errorf("%v allocations for two keys", n)
	}
	before := b.app.Stats.Pixels
	b.Tap(five)
	// Both framebuffers get the display once and the key twice.
	d, k := b.page.display.Size(), five.Size()
	if n, most := b.app.Stats.Pixels-before, 2*d.W*d.H+4*k.W*k.H; n > most {
		t.Errorf("%d pixels painted for a key, more than %d", n, most)
	}
}
