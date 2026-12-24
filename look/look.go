// Package look is what the pages of all apps have in common: colours, a few
// widgets, a way to draw icons and one to move things.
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
	c.ScrollBar, c.SurfaceContainerHighest = paint.Hex(0xB5A898), paint.Hex(0xE8DFD2)
	c.Error = paint.Hex(0xC92A2A)
	c.DisabledSurface, c.OnDisabled = paint.Hex(0xE4DBCF), paint.Hex(0xA3988B)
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
	c.ScrollBar, c.SurfaceContainerHighest = paint.Hex(0x807468), paint.Hex(0x403428)
	c.Error = paint.Hex(0xFF8787)
	c.DisabledSurface, c.OnDisabled = paint.Hex(0x2C241C), paint.Hex(0x7A6E62)
	return t
}()

// IsDark reports whether t is Dark, for colours that the theme doesn't have.
func IsDark(t *tw.Theme) bool { return t.Colors.Surface == Dark.Colors.Surface }
