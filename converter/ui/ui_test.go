package ui

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/widgettest"

	"tinyutils/converter/units"
	"tinyutils/keep"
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
	name string
}

// start begins with empty memory.
func start(t *testing.T, i int) *bench {
	keep.Use(&keep.Memory{})
	return restart(t, i)
}

// restart begins with what was saved.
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

// tap taps the key for each character; "b" is Backspace.
func (b *bench) tap(keys string) {
	b.t.Helper()
	for _, r := range keys {
		if r == 'b' {
			r = '\b'
		}
		b.Tap(b.key(units.Key(r)))
	}
}

func (b *bench) key(k units.Key) *key {
	for i := range b.page.pad.keys {
		if b.page.pad.keys[i].key == k {
			return &b.page.pad.keys[i]
		}
	}
	b.t.Fatal("no key", string(rune(k)))
	return nil
}

func (b *bench) want(input, from, result, to string) {
	b.t.Helper()
	s := &b.page.sides
	if s[0].amount.number != input || s[0].unit.Symbol != from || s[1].amount.number != result || s[1].unit.Symbol != to {
		b.t.Errorf("%s: %s %s = %s %s; want %s %s = %s %s", b.name,
			s[0].amount.number, s[0].unit.Symbol, s[1].amount.number, s[1].unit.Symbol, input, from, result, to)
	}
}

// pick opens a list by tapping w and taps a row of it.
func (b *bench) pick(w tw.Widget, name string) {
	b.t.Helper()
	b.Tap(w)
	b.Wait(2 * time.Second)
	b.pickOpen(name)
}

func (b *bench) pickOpen(name string) {
	b.t.Helper()
	c := b.page.open
	for i, it := range c.items {
		if it.name != name {
			continue
		}
		c.list.ScrollTo(i * b.app.Theme().TileHeight)
		b.Wait(2 * time.Second)
		b.Tap(c.list.Item(i))
		b.Wait(time.Second)
		if b.app.CanPop() {
			b.t.Fatal("the list is still open")
		}
		return
	}
	b.t.Fatal("no", name)
}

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

// shot saves the screen as a picture if SHOTS names a folder.
func (b *bench) shot(name string) {
	b.step()
	if dir := os.Getenv("SHOTS"); dir != "" {
		if err := b.SavePNG(filepath.Join(dir, "converter-"+b.name+"-"+name+".png")); err != nil {
			b.t.Fatal(err)
		}
	}
}

func TestUse(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		b.want("1", "in", "2.54", "cm")
		b.tap("12.5")
		b.want("12.5", "in", "31.75", "cm")
		b.shot("light")
		b.Tap(find[*tw.IconButton](b.page.Body.(*tw.Builder).ChildAt(0).(*tw.Padding).Child.(*tw.Column).Children[2]))
		b.want("12.5", "cm", "4.9212598", "in")
		b.tap("±") // off
		b.want("12.5", "cm", "4.9212598", "in")

		b.Tap(&b.page.sides[0])
		b.Wait(2 * time.Second)
		b.shot("units")
		b.pickOpen("Miles")
		b.want("12.5", "mi", "792,000", "in")

		b.Tap(&b.page.category)
		b.Wait(2 * time.Second)
		b.shot("categories")
		b.pickOpen("Temperature")
		b.want("12.5", "°F", "–10.833333", "°C")
		b.tap("40±")
		b.want("–40", "°F", "–40", "°C")
		b.Tap(find[*look.ThemeButton](b.page))
		b.shot("dark")
		b.tap("000")
		b.want("–40,000", "°F", "Below absolute zero", "°C")
		b.shot("dark-zero")

		b.pick(&b.page.category, "Volume")
		b.want("40,000", "cup", "9,463,529.5", "ml")
		b.Tap(&b.page.sides[1])
		b.Wait(2 * time.Second)
		b.shot("dark-units")
		b.pickOpen("Imperial fl. ounces")
		b.tap("123456789012")
		b.shot("dark-long")
		b.Tap(find[*look.ThemeButton](b.page))
		b.pick(&b.page.sides[1], "Metric tablespoons")
		b.tap("bbbbbbbbbbb.000001")
		b.shot("light-volume")

		// Going back without choosing changes nothing.
		b.Tap(&b.page.sides[1])
		b.Wait(time.Second)
		b.app.Pop()
		b.Wait(time.Second)
		b.want("1.000001", "cup", "15.772565", "15 ml")
	}
}

// TestFits looks at the widest numbers and all names.
func TestFits(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		th := b.app.Theme()
		w := b.page.sides[0].Size().W - 2*th.Px(16)
		for _, s := range []string{"123,456,789,012.", "–123,456,789,012", "–1.2345678e–12", "888,888,888,888", "0.00000012345678"} {
			if f := numberFont(th, s, w); f.Width(s) > w {
				t.Errorf("%s: %s is %d wide, of %d", b.name, s, f.Width(s), w)
			}
		}
		if s := "Below absolute zero"; th.Fonts[tw.LabelLarge].Width(s) > w {
			t.Error(b.name, s)
		}
		for _, k := range units.Categories {
			for _, u := range k.Units {
				if n := th.Fonts[tw.LabelLarge].Width(u.Name) + th.IconSize; n > w {
					t.Errorf("%s: %s is %d wide, of %d", b.name, u.Name, n, w)
				}
				f := th.Fonts[tw.BodyMedium]
				if n := f.Width(u.Name) + f.Width(u.Symbol) + th.IconSize + th.Px(60); n > b.W {
					t.Errorf("%s: the row of %s is %d wide", b.name, u.Name, n)
				}
			}
		}
		for i := range b.page.pad.keys {
			if s, least := b.page.pad.keys[i].Size(), th.Px(58); s.W < least || s.H < least {
				t.Errorf("%s: a key of %v", b.name, s)
			}
		}
	}
}

// TestFastFingers puts a second finger down before the first lifts, which the
// touchscreen reports as one that jumps.
func TestFastFingers(t *testing.T) {
	b := start(t, 0)
	for _, k := range "1239" {
		at := b.key(units.Key(k)).Bounds()
		b.X, b.Y, b.Down = (at.X0+at.X1)/2, (at.Y0+at.Y1)/2, true
		b.step()
		b.X += 3 // a finger is never quite still
		b.step()
	}
	b.Down = false
	b.step()
	b.want("1,239", "in", "3,147.06", "cm")
	for i := range b.page.pad.keys {
		if b.page.pad.keys[i].pressed {
			t.Error("still pressed:", b.page.pad.keys[i].label)
		}
	}
}

func TestRestart(t *testing.T) {
	b := start(t, 0)
	b.pick(&b.page.category, "Weight")
	b.pick(&b.page.sides[1], "Stones")
	b.tap("150")
	b.pick(&b.page.category, "Data")
	keep.Flush()

	b = restart(t, 1)
	b.want("150", "GB", "139.69839", "GiB")
	b.pick(&b.page.category, "Weight")
	b.want("150", "lb", "10.714286", "st")
	b.tap("7")
	b.want("7", "lb", "0.5", "st")

	for _, bad := range [][]byte{{}, {9}, {1}, {1, 0, 200, 'x'}, make([]byte, keep.Max)} {
		if err := keep.Save(keep.Converter, bad); err != nil {
			t.Fatal(err)
		}
		restart(t, 0).want("1", "in", "2.54", "cm")
	}
}

func TestTypist(t *testing.T) {
	b := start(t, 0)
	var p look.Typist = b.page
	for _, r := range "x12,34\b" {
		p.Type(r)
	}
	b.want("12.3", "in", "31.242", "cm")
	p.Type(0x7F)
	b.want("0", "in", "0", "cm")
}

func TestFewPixelsAndMemory(t *testing.T) {
	for i := range screens {
		b := start(t, i)
		b.step()
		b.step()
		shown := b.Shown
		if n := testing.AllocsPerRun(100, b.step); n != 0 || b.Shown != shown {
			t.Errorf("idle: %v allocations a frame, %d frames drawn", n, b.Shown-shown)
		}
		five, clear := b.key('5'), b.key(units.Clear)
		n := testing.AllocsPerRun(100, func() { b.Tap(five); b.Tap(clear) })
		t.Logf("%s: %v allocations for two keys", b.name, n)
		if n > 16 {
			t.Errorf("%v allocations for two keys", n)
		}
		before := b.app.Stats.Pixels
		b.Tap(five)
		// Both framebuffers get the numbers once and the key twice.
		d, k := b.page.sides[0].amount.Size(), five.Size()
		got, most := b.app.Stats.Pixels-before, 9*d.W*d.H/2+4*k.W*k.H
		t.Logf("%s: %d pixels for a key, of %d", b.name, got, b.W*b.H)
		if got > most {
			t.Errorf("%d pixels painted for a key, more than %d", got, most)
		}
	}
}
