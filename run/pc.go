//go:build !tinygo

package run

import (
	"flag"
	"log"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/backend/desktop"

	"tinyutils/clock"
	"tinyutils/keep"
	"tinyutils/look"
	"tinyutils/wifi"
)

// Main shows the page that new makes in a window until that is closed. With
// -small, it is like on the 3.5 inch board.
func Main(title string, new func() tw.Widget) {
	small := flag.Bool("small", false, "320x480, like the 3.5 inch screen")
	flag.Parse()
	load()
	clock.Set(time.Now())
	w, h, sizes := 480, 800, &tw.Regular
	if *small {
		w, h, sizes = 320, 480, &tw.Compact
	}
	win := desktop.Open(title, w, h)
	win.Density = sizes
	page := new()
	var pointer tw.Pointer = win
	if t, ok := page.(look.Typist); ok {
		pointer = &keyboard{Window: win, to: t}
	}
	app := tw.NewApp(win, pointer, page)
	prepare(app)
	go func() {
		var t ticker
		for range time.Tick(50 * time.Millisecond) {
			app.Post(func() { t.tick(time.Now()) })
		}
	}()
	err := win.Run(app)
	keep.Flush()
	if err != nil {
		log.Fatal(err)
	}
}

// Online is Main with a pretend Wi-Fi, whose password is "password".
func Online(title string, new func() tw.Widget) {
	wifi.Board.Radio = &wifi.Fake{Delay: time.Second}
	wifi.Board.Fetch = func() (time.Duration, error) { return 0, nil } // the PC's clock is right
	wifi.Board.Start()
	go wifi.Board.Work()
	Main(title, new)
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
