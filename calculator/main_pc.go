//go:build !tinygo

package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/backend/desktop"

	"tinyutils/calculator/calc"
	"tinyutils/calculator/ui"
	"tinyutils/look"
)

func main() {
	win := desktop.Open("Calculator", 480, 800)
	page := ui.New()
	app := tw.NewApp(win, &keyboard{Window: win, press: page.Press}, page)
	app.SetTheme(&look.Light)
	if err := win.Run(app); err != nil {
		log.Fatal(err)
	}
}

// keyboard adds the PC's keyboard to the mouse. The toolkit passes on what is
// typed only to text fields, but it asks for the mouse in every frame.
type keyboard struct {
	*desktop.Window
	press func(calc.Key)
	typed []rune
}

func (k *keyboard) Read() (x, y int, down bool, err error) {
	k.typed = ebiten.AppendInputChars(k.typed[:0])
	for _, r := range k.typed {
		switch {
		case r >= '0' && r <= '9', r == '+', r == '-', r == '*', r == '/', r == '=', r == '%', r == 'c':
			k.press(calc.Key(r))
		case r == '.' || r == ',':
			k.press(calc.Point)
		}
	}
	for from, to := range map[ebiten.Key]calc.Key{
		ebiten.KeyEnter: calc.Equals, ebiten.KeyNumpadEnter: calc.Equals,
		ebiten.KeyBackspace: calc.Backspace,
		ebiten.KeyEscape:    calc.Clear, ebiten.KeyDelete: calc.Clear,
	} {
		if inpututil.IsKeyJustPressed(from) {
			k.press(to)
		}
	}
	return k.Window.Read()
}
