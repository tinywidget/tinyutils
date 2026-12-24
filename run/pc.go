//go:build !tinygo

package run

import (
	"flag"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/backend/desktop"

	"tinyutils/look"
)

// Main shows page in a window until that is closed. With -small, it is like
// on the 3.5 inch board.
func Main(title string, page tw.Widget) {
	small := flag.Bool("small", false, "320x480, like the 3.5 inch screen")
	flag.Parse()
	w, h, sizes := 480, 800, &tw.Regular
	if *small {
		w, h, sizes = 320, 480, &tw.Compact
	}
	win := desktop.Open(title, w, h)
	win.Density = sizes
	var pointer tw.Pointer = win
	if t, ok := page.(look.Typist); ok {
		pointer = &keyboard{Window: win, to: t}
	}
	app := tw.NewApp(win, pointer, page)
	app.SetTheme(&look.Light)
	if err := win.Run(app); err != nil {
		log.Fatal(err)
	}
}

// keyboard adds the PC's keyboard to the mouse. The toolkit passes on what is
// typed only to text fields, but it asks for the mouse in every frame.
type keyboard struct {
	*desktop.Window
	to    look.Typist
	typed []rune
}

func (k *keyboard) Read() (x, y int, down bool, err error) {
	k.typed = ebiten.AppendInputChars(k.typed[:0])
	for _, r := range k.typed {
		k.to.Type(r)
	}
	for _, key := range [...]struct {
		from ebiten.Key
		to   rune
	}{
		{ebiten.KeyEnter, '\n'}, {ebiten.KeyNumpadEnter, '\n'},
		{ebiten.KeyBackspace, '\b'}, {ebiten.KeyDelete, 0x7F},
	} {
		if inpututil.IsKeyJustPressed(key.from) {
			k.to.Type(key.to)
		}
	}
	return k.Window.Read()
}
