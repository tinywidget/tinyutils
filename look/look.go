// Package look is what the apps have in common: their colours, the button to
// change those, and a way to draw icons.
package look

import (
	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"
)

// Light and Dark are the toolkit's themes in warmer colours.
var Light = func() tw.Theme {
	t := tw.Light
	c := &t.Colors
	c.Primary, c.OnPrimary, c.PrimaryPressed = paint.Hex(0xD9480F), paint.Hex(0xFFFFFF), paint.Hex(0xA83508)
	c.Surface, c.OnSurface = paint.Hex(0xF6F1EA), paint.Hex(0x26211C)
	c.SurfaceContainer, c.OnSurfaceVariant = paint.Hex(0xE8E4D8), paint.Hex(0x6E645A)
	c.SurfacePressed, c.Dialog = paint.Hex(0xDFD4C6), paint.Hex(0xFCF9F5)
	c.Key, c.KeySpecial = paint.Hex(0xFFFFFF), paint.Hex(0xDED2C2)
	c.OutlineVariant, c.Outline = paint.Hex(0xD8CCBD), paint.Hex(0x8C8073)
	c.ScrollBar = paint.Hex(0xB5A898)
	c.Error = paint.Hex(0xC92A2A)
	return t
}()

var Dark = func() tw.Theme {
	t := tw.Dark
	c := &t.Colors
	c.Primary, c.OnPrimary, c.PrimaryPressed = paint.Hex(0xFF9A56), paint.Hex(0x3A1600), paint.Hex(0xE07B35)
	c.Surface, c.OnSurface = paint.Hex(0x181410), paint.Hex(0xF3ECE4)
	c.SurfaceContainer, c.OnSurfaceVariant = paint.Hex(0x282018), paint.Hex(0xB5A99C)
	c.SurfacePressed, c.Dialog = paint.Hex(0x504438), paint.Hex(0x302820)
	c.Key, c.KeySpecial = paint.Hex(0x302820), paint.Hex(0x504438)
	c.OutlineVariant, c.Outline = paint.Hex(0x403428), paint.Hex(0x9C9083)
	c.ScrollBar = paint.Hex(0x807468)
	c.Error = paint.Hex(0xFF8787)
	return t
}()

// ThemeButton changes between Light and Dark. The app has to start in Light.
func ThemeButton() tw.Widget {
	dark := false
	b := &tw.IconButton{Icon: moon}
	b.OnPressed = func() {
		dark = !dark
		if dark {
			b.Icon = sun
			b.App().SetTheme(&Dark)
		} else {
			b.Icon = moon
			b.App().SetTheme(&Light)
		}
	}
	return b
}

var moon = Icon(func(p *Pen) {
	p.Dot(15, 17, 11)
	p.Erase = true
	p.Dot(20, 12, 9)
})

var sun = Icon(func(p *Pen) {
	p.Dot(16, 16, 6)
	for _, d := range [][2]float32{{1, 0}, {0.71, 0.71}, {0, 1}, {-0.71, 0.71}, {-1, 0}, {-0.71, -0.71}, {0, -1}, {0.71, -0.71}} {
		p.Line(2.5, 16+d[0]*10, 16+d[1]*10, 16+d[0]*12.5, 16+d[1]*12.5)
	}
})

// IsDark reports whether t is Dark, for colours that the theme doesn't have.
func IsDark(t *tw.Theme) bool { return t.Colors.Surface == Dark.Colors.Surface }
