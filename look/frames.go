package look

import (
	"time"

	tw "github.com/tinywidget/tinywidget"
)

// Frames calls a function in every frame, for things that move. After Start,
// that goes on for as long as Each returns true, also while the page isn't
// shown. It takes no memory and no goroutine.
type Frames struct {
	Each func(now time.Time) (again bool)

	app     *tw.App
	call    func() // frame; kept, because making it takes memory
	waiting bool   // for the next frame
}

// Start begins, unless it is going on already.
func (f *Frames) Start(app *tw.App) {
	if f.waiting {
		return
	}
	if f.call == nil {
		f.call = f.frame
	}
	f.app, f.waiting = app, true
	app.Post(f.call)
}

func (f *Frames) frame() {
	f.waiting = false
	if f.Each(f.app.Clock()) {
		f.Start(f.app)
	}
}
