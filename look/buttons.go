package look

import (
	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint/icons"
)

// ThemeButton changes between Light and Dark for the whole app.
type ThemeButton struct{ tw.IconButton }

func (b *ThemeButton) Mount() { b.OnPressed = b.change }

// Layout also runs after another ThemeButton has changed the theme.
func (b *ThemeButton) Layout(c tw.Constraints) tw.Size {
	b.Icon = moon
	if IsDark(b.Theme()) {
		b.Icon = sun
	}
	return b.IconButton.Layout(c)
}

func (b *ThemeButton) change() { SetDark(b.App(), !IsDark(b.Theme())) }

// OnTheme is told when someone chooses a theme, so that it can be remembered.
var OnTheme = func(dark bool) {}

// SetDark changes the theme of the whole app.
func SetDark(app *tw.App, dark bool) {
	if dark {
		app.SetTheme(&Dark)
	} else {
		app.SetTheme(&Light)
	}
	OnTheme(dark)
}

// BackButton leaves an app that was opened from the launcher. An app that runs
// by itself has nothing to go back to, and there the button takes no room.
type BackButton struct {
	tw.IconButton
	needed bool
}

func (b *BackButton) Mount() {
	b.needed = b.App().CanPop()
	b.Icon, b.OnPressed = icons.ArrowBack, b.App().Pop
}

func (b *BackButton) Layout(c tw.Constraints) tw.Size {
	if !b.needed {
		return tw.Size{}
	}
	return b.IconButton.Layout(c)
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
