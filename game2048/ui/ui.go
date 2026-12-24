// Package ui is the page that 2048 is played on.
package ui

import (
	"encoding/binary"
	"strconv"

	tw "github.com/tinywidget/tinywidget"

	"tinyutils/game2048/board"
	"tinyutils/keep"
	"tinyutils/look"
)

// Page is the whole app.
type Page struct {
	tw.Scaffold
	field  field
	game   *board.Game
	best   uint32
	random uint64

	// The finger that swipes.
	x, y   int
	swiped bool // or it isn't down

	score, high, message   *tw.Value[string]
	playing, reached, over *tw.Value[bool]
	undoButton             *look.SoftButton

	save  func() []byte // encode; kept, because making it takes memory
	saved [headSize + board.MaxSize]byte
}

// New builds the app, with the game that was saved.
func New() *Page {
	p := &Page{
		score: tw.NewValue(""), high: tw.NewValue(""), message: tw.NewValue(""),
		playing: tw.NewValue(true), reached: tw.NewValue(false), over: tw.NewValue(false),
		swiped: true,
	}
	p.save = p.encode
	p.field.done = p.refresh
	p.undoButton = look.NewSoftButton("Undo", p.undo)
	p.decode(keep.Load(keep.Game2048))
	p.Body = &tw.Builder{Builder: p.build}
	return p
}

func (p *Page) build(t *tw.Theme) tw.Widget {
	number := func(label string, v *tw.Value[string]) tw.Widget {
		return &tw.Expanded{Child: &tw.Column{MainAxisSize: tw.MainAxisMin, Children: []tw.Widget{
			&tw.Text{Data: label, Style: tw.BodySmall}, &tw.Text{Value: v, Style: tw.TitleLarge},
		}}}
	}
	buttons := func(shown *tw.Value[bool], left, right tw.Widget) tw.Widget {
		return &tw.Visibility{Visible: shown, Child: &tw.Row{Spacing: t.Px(8), Children: []tw.Widget{
			&tw.Expanded{Child: left}, &tw.Expanded{Child: right},
		}}}
	}
	return &tw.Padding{Padding: tw.All(t.Px(8)), Child: &tw.Column{
		Spacing: t.Px(8),
		Children: []tw.Widget{
			&tw.Row{Children: []tw.Widget{
				&look.BackButton{},
				number("Score", p.score),
				number("Best", p.high),
				&look.ThemeButton{},
			}},
			&tw.Expanded{Child: &p.field},
			&tw.SizedBox{Height: t.Px(36), Child: &tw.Center{Child: &tw.Text{Value: p.message, MaxLines: 1}}},
			&tw.SizedBox{Height: t.ButtonHeight, Child: &tw.Column{Children: []tw.Widget{
				buttons(p.playing, p.undoButton, look.NewSoftButton("New game", p.askNewGame)),
				buttons(p.reached, look.NewSoftButton("New game", p.askNewGame), &tw.FilledButton{Label: "Keep going", OnPressed: p.goOn}),
				buttons(p.over, look.NewSoftButton("Undo", p.undo), &tw.FilledButton{Label: "New game", OnPressed: p.newGame}),
			}}},
		},
	}}
}

// Mount runs when the page is shown, for the first time or again.
func (p *Page) Mount() {
	if p.game == nil {
		p.begin()
	}
	p.refresh()
}

// dice returns a random number. When someone opens the app or swipes is where
// the randomness comes from.
func (p *Page) dice() uint64 {
	p.random += uint64(p.App().Clock().UnixNano()) + 0x9E3779B97F4A7C15
	r := p.random
	r = (r ^ r>>30) * 0xBF58476D1CE4E5B9
	r = (r ^ r>>27) * 0x94D049BB133111EB
	return r ^ r>>31
}

func (p *Page) begin() {
	p.game = board.New(p.dice())
	p.field.show(p.game.Cells)
	p.refresh()
}

// changed shows a new state of the game at once, and has it saved.
func (p *Page) changed() {
	p.field.show(p.game.Cells)
	p.refresh()
	keep.Later(keep.Game2048, p.save)
}

// refresh shows everything except the tiles.
func (p *Page) refresh() {
	g := p.game
	p.showNumbers()
	reached, over := g.Reached(), g.Over()
	switch {
	case reached:
		p.message.Set("You made 2048!")
	case over:
		p.message.Set("No more moves.")
	case !g.Moves() && g.Score == 0:
		p.message.Set("Swipe to slide all tiles.")
	default:
		p.message.Set("")
	}
	p.playing.Set(!reached && !over)
	p.reached.Set(reached)
	p.over.Set(over && !reached)
}

// showNumbers doesn't wait for the tiles, and neither does the button for undo.
func (p *Page) showNumbers() {
	p.score.Set(strconv.Itoa(int(p.game.Score)))
	p.high.Set(strconv.Itoa(int(p.best)))
	if off := !p.game.Moves(); off != (p.undoButton.OnPressed == nil) {
		p.undoButton.OnPressed = p.undo
		if off {
			p.undoButton.OnPressed = nil
		}
		p.undoButton.MarkPaint()
	}
}

func (p *Page) move(d board.Direction) {
	g := p.game
	if g.Reached() {
		return
	}
	slide, moved := g.Move(d)
	if !moved {
		return
	}
	added := g.Add(p.dice())
	p.best = max(p.best, g.Score)
	p.showNumbers()
	p.field.move(slide, g.Cells, added, p.App().Clock())
	keep.Later(keep.Game2048, p.save)
}

func (p *Page) undo() {
	if p.game.Undo() {
		p.changed()
	}
}

func (p *Page) goOn() {
	p.game.GoOn = true
	p.changed()
}

func (p *Page) newGame() {
	p.begin()
	p.changed()
}

// askNewGame asks first if there is something to lose.
func (p *Page) askNewGame() {
	if !p.game.Moves() {
		p.newGame()
		return
	}
	app := p.App()
	app.ShowDialog(&tw.AlertDialog{
		Title: "New game?", Text: "This ends the game you are playing.",
		Actions: []tw.Widget{
			&tw.TextButton{Label: "Cancel", OnPressed: app.Pop},
			&tw.TextButton{Label: "New game", OnPressed: func() {
				app.Pop()
				p.newGame()
			}},
		},
	})
}

// Pointer gets every touch that isn't on a button, so one can swipe anywhere.
// The tiles move as soon as the direction is clear.
func (p *Page) Pointer(e tw.PointerEvent) {
	t := p.Theme()
	switch e.Kind {
	case tw.PointerDown:
		p.x, p.y, p.swiped = e.X, e.Y, false
	case tw.PointerMove:
		p.swipe(e.X-p.x, e.Y-p.y, t.Px(28), 3)
	case tw.PointerUp: // a short or slanting one, or too fast to be seen before
		p.swipe(e.X-p.x, e.Y-p.y, t.DragSlop+1, 2)
		p.swiped = true
	default:
		p.swiped = true
	}
}

// swipe moves the tiles if the finger went at least so far, and halves/2 times
// as far as in the other direction.
func (p *Page) swipe(dx, dy, least, halves int) {
	wide, high := max(dx, -dx), max(dy, -dy)
	if p.swiped || max(wide, high) < least || 2*max(wide, high) < halves*min(wide, high) {
		return
	}
	p.swiped = true
	switch {
	case wide >= high && dx < 0:
		p.move(board.Left)
	case wide >= high:
		p.move(board.Right)
	case dy < 0:
		p.move(board.Up)
	default:
		p.move(board.Down)
	}
}

// Type plays with a PC's keyboard.
func (p *Page) Type(r rune) {
	if p.App() == nil {
		return
	}
	switch r {
	case 'a', 'A':
		p.move(board.Left)
	case 'd', 'D':
		p.move(board.Right)
	case 'w', 'W':
		p.move(board.Up)
	case 's', 'S':
		p.move(board.Down)
	case 'u', 'U', '\b':
		p.undo()
	}
}

const (
	version  = 1
	headSize = 1 + 4 // the version and the best score
)

func (p *Page) encode() []byte {
	b := append(p.saved[:0], version)
	b = binary.LittleEndian.AppendUint32(b, p.best)
	return p.game.Append(b)
}

// decode leaves everything new if b is damaged.
func (p *Page) decode(b []byte) {
	if len(b) < headSize || b[0] != version {
		return
	}
	g := board.Parse(b[headSize:])
	if g == nil {
		return
	}
	p.game = g
	p.best = max(binary.LittleEndian.Uint32(b[1:]), g.Score)
	p.field.show(g.Cells)
}
