// Package ui is the page that Solitaire is played on.
package ui

import (
	"encoding/binary"
	"strconv"
	"time"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"

	"tinyutils/keep"
	"tinyutils/look"
	"tinyutils/solitaire/klondike"
)

// finishTime is how long it takes from one card to the next while the game
// finishes by itself.
const finishTime = 90 * time.Millisecond

// Page is the whole app.
type Page struct {
	tw.Scaffold
	table *table
	best  [2]int // in seconds, or 0, for draw one and draw three
	seed  uint64

	// The clock goes from the first move, but not while nobody sees the game.
	app     *tw.App
	frames  look.Frames
	started bool
	going   bool
	began   time.Time     // when it last started to go
	played  time.Duration // before that

	finishing bool
	next      time.Time // when it makes the next move

	clock                clock
	moves, message, mode *tw.Value[string]
	playing, over        *tw.Value[bool]
	canFinish, cannot    *tw.Value[bool]
	undo                 *look.SoftButton
	saved                []byte // for encode, so that it takes no more memory
}

// New builds the app, with the game that was saved or a new one of draw one.
func New() *Page {
	p := &Page{
		table: newTable(),
		moves: tw.NewValue(""), message: tw.NewValue(""), mode: tw.NewValue(""),
		playing: tw.NewValue(true), over: tw.NewValue(false),
		canFinish: tw.NewValue(false), cannot: tw.NewValue(true),
		undo:  look.NewSoftButton("Undo", nil),
		saved: make([]byte, 0, saveMax),
	}
	p.table.onTap, p.table.onDrop = p.tap, p.drop
	p.frames.Each = p.tick
	draw := 1
	if g := p.decode(keep.Load(keep.Solitaire)); g != nil {
		draw, p.table.game = g.Draw, g
	}
	if g := p.table.game; g == nil || g.Won() {
		p.deal(draw)
	}
	p.refresh()
	p.Body = &tw.Builder{Builder: p.build}
	return p
}

func (p *Page) build(t *tw.Theme) tw.Widget {
	return &tw.Padding{Padding: tw.All(t.Px(4)), Child: &tw.Column{
		Spacing: t.Px(8),
		Children: []tw.Widget{
			&tw.Row{Children: []tw.Widget{
				&look.BackButton{},
				&tw.SizedBox{Width: t.Px(8)},
				&tw.Icon{Icon: cardIcon},
				&tw.SizedBox{Width: t.Px(12)},
				&tw.Expanded{Child: &tw.Text{Value: p.moves, MaxLines: 1}},
				&p.clock,
				&look.ThemeButton{},
			}},
			&tw.Expanded{Child: p.table},
			&tw.SizedBox{Height: t.ButtonHeight, Child: &tw.Column{Children: []tw.Widget{
				&tw.Visibility{Visible: p.playing, Child: &tw.Row{Children: []tw.Widget{
					p.undo,
					&tw.Expanded{Child: &tw.Column{Children: []tw.Widget{
						&tw.Visibility{Visible: p.canFinish, Child: &tw.FilledButton{Label: "Finish", OnPressed: p.finish}},
						&tw.Visibility{Visible: p.cannot, Child: &tw.SizedBox{Height: t.ButtonHeight, Child: &tw.Center{
							Child: &tw.Text{Value: p.mode, Style: tw.BodySmall},
						}}},
					}}},
					look.NewSoftButton("New", p.askNew),
				}}},
				&tw.Visibility{Visible: p.over, Child: &tw.Row{Children: []tw.Widget{
					&tw.SizedBox{Width: t.Px(12)},
					&tw.Expanded{Child: &tw.Text{Value: p.message, MaxLines: 2}},
					&tw.FilledButton{Label: "New game", OnPressed: p.askNew},
				}}},
			}}},
		},
	}}
}

// deal starts another game. On a board the time since it started may be all
// there is to make games differ, so the last game's seed counts too.
func (p *Page) deal(draw int) {
	p.seed = p.seed*6364136223846793005 + uint64(time.Now().UnixNano())
	p.table.show(klondike.Deal(draw, p.seed))
	p.started, p.going, p.finishing, p.played = false, false, false, 0
}

func (p *Page) newGame(draw int) {
	p.deal(draw)
	p.refresh()
	p.save()
}

// refresh shows what changed around the cards.
func (p *Page) refresh() {
	g := p.table.game
	won := g.Won()
	unit := " moves"
	if g.Moves == 1 {
		unit = " move"
	}
	p.moves.Set(strconv.Itoa(g.Moves) + unit)
	p.mode.Set(modes[mode(g)])
	p.clock.show(p.seconds())
	p.playing.Set(!won)
	p.over.Set(won)
	p.table.locked = p.finishing
	can := g.CanFinish() && !p.finishing
	p.canFinish.Set(can)
	p.cannot.Set(!can)
	if was := p.undo.OnPressed != nil; was != g.CanUndo() {
		p.undo.OnPressed = nil
		if !was {
			p.undo.OnPressed = p.takeBack
		}
		p.undo.MarkPaint()
	}
}

var modes = [2]string{"Draw one", "Draw three"}

// mode is the number of a game's kind, for best and modes.
func mode(g *klondike.Game) int { return g.Draw / 2 }

// tap is a short touch of a pile's top n cards.
func (p *Page) tap(from klondike.Pile, n int) {
	g := p.table.game
	if from == klondike.Stock {
		if g.Turn() {
			// All the waste at once goes back without gliding: that would be
			// up to 24 cards on top of each other.
			p.moved(len(g.Cards(klondike.Waste)) > 0)
		}
		return
	}
	if from >= klondike.Foundation && from < klondike.Column {
		return // it is where it belongs
	}
	if to, ok := g.Best(from, n); ok {
		g.Move(from, n, to)
		p.moved(true)
	}
}

func (p *Page) drop(from klondike.Pile, n int, to klondike.Pile) {
	p.table.game.Move(from, n, to)
	p.moved(true)
}

// moved is called after every change of the game.
func (p *Page) moved(glide bool) {
	g := p.table.game
	p.started = true
	p.Resume()
	p.table.update(glide)
	if g.Won() {
		p.Pause()
		p.finishing = false
		p.win(g)
	}
	p.refresh()
	p.save()
}

func (p *Page) win(g *klondike.Game) {
	s, best := max(p.seconds(), 1), &p.best[mode(g)]
	text := "You won in " + minutes(s) + "."
	if *best == 0 || s < *best {
		*best = s
		text += "\nBest time!"
	} else {
		text += "\nBest: " + minutes(*best)
	}
	p.message.Set(text)
}

func (p *Page) takeBack() {
	p.finishing = false
	g := p.table.game
	waste := len(g.Cards(klondike.Waste))
	if g.Undo() {
		p.moved(len(g.Cards(klondike.Waste)) <= waste+1)
	}
}

func (p *Page) finish() {
	p.finishing, p.next = true, p.app.Clock()
	p.Resume()
	p.refresh()
}

// Mount runs when the page is shown, for the first time or again.
func (p *Page) Mount() {
	p.app = p.App()
	p.Resume()
}

// Unmount runs when it has gone.
func (p *Page) Unmount() {
	p.Pause()
	if p.started && !p.table.game.Won() {
		keep.Later(keep.Solitaire, p.encode) // for the time
	}
}

// Resume lets the clock go, if a game is being played.
func (p *Page) Resume() {
	if !p.going && p.started && !p.table.game.Won() {
		p.going, p.began = true, p.app.Clock()
		p.frames.Start(p.app)
	}
}

// Pause stops the clock. The page does that by itself when it is closed;
// this is for when something else covers it.
func (p *Page) Pause() {
	if p.going {
		p.played += p.app.Clock().Sub(p.began)
		p.going = false
		p.save()
	}
	if p.finishing {
		p.finishing = false
		p.refresh()
	}
}

// seconds is the time played.
func (p *Page) seconds() int {
	d := p.played
	if p.going {
		d += p.app.Clock().Sub(p.began)
	}
	return int(d / time.Second)
}

// tick runs in every frame while the clock goes.
func (p *Page) tick(now time.Time) bool {
	if !p.going {
		return false
	}
	p.clock.show(p.seconds())
	if p.finishing && now.Sub(p.next) >= 0 {
		p.next = now.Add(finishTime)
		p.table.game.Finish()
		p.moved(len(p.table.game.Cards(klondike.Stock)) == 0 || len(p.table.game.Cards(klondike.Waste)) > 0)
	}
	return true
}

// askNew asks what to play next, and so also whether to end this game.
func (p *Page) askNew() {
	p.Pause()
	rows := &asking{page: p}
	rows.MainAxisSize, rows.CrossAxisAlignment = tw.MainAxisMin, tw.CrossAxisStretch
	for i, title := range modes {
		best := "No time yet"
		if p.best[i] > 0 {
			best = "Best " + minutes(p.best[i])
		}
		rows.Children = append(rows.Children, &tw.ListTile{Title: title, Subtitle: best, OnTap: func() {
			p.app.Pop()
			p.newGame(1 + 2*i)
		}})
	}
	text := ""
	if p.started && !p.table.game.Won() {
		text = "This ends the game that you are playing."
	}
	p.app.ShowDialog(&tw.AlertDialog{
		Title: "New game", Text: text, Content: rows,
		Actions: []tw.Widget{&tw.TextButton{Label: "Cancel", OnPressed: p.app.Pop}},
	})
}

// asking is what is in the dialog. The clock goes on when that closes.
type asking struct {
	tw.Column
	page *Page
}

func (a *asking) Unmount() { a.page.Resume() }

// clock shows the time played. It takes no memory, unlike a Text.
type clock struct {
	tw.Node
	seconds int
}

func (c *clock) show(s int) {
	if s = min(s, 99*60+59); s != c.seconds {
		c.seconds = s
		c.MarkPaint()
	}
}

func (c *clock) Layout(tw.Constraints) tw.Size {
	f := c.Theme().Fonts[tw.TitleLarge]
	return tw.Size{W: 4*f.RuneWidth('0') + f.RuneWidth(':'), H: f.Height()}
}

func (c *clock) Paint(to *paint.Canvas) {
	f, col, s := c.Theme().Fonts[tw.TitleLarge], c.Theme().Colors.OnSurface, c.seconds
	x := 0
	if s >= 600 {
		to.Rune(f, 0, 0, digit(s/600), col)
	}
	x += f.RuneWidth('0') // the figures are all as wide
	x = to.Rune(f, x, 0, digit(s/60%10), col)
	x = to.Rune(f, x, 0, ':', col)
	x = to.Rune(f, x, 0, digit(s/10%6), col)
	to.Rune(f, x, 0, digit(s%10), col)
}

func digit(n int) rune { return '0' + rune(n) }

// minutes writes 75 seconds as 1:15.
func minutes(s int) string {
	s = min(s, 99*60+59)
	return strconv.Itoa(s/60) + ":" + strconv.Itoa(s/10%6) + strconv.Itoa(s%10)
}

const (
	version  = 1 // of what encode writes
	saveHead = 1 + 4 + 2*4 + 8
	saveMax  = saveHead + klondike.SaveMax
)

func (p *Page) save() { keep.Later(keep.Solitaire, p.encode) }

// encode is what is saved: the version, the time played, the best times, the
// seed and the game.
func (p *Page) encode() []byte {
	b := append(p.saved[:0], version)
	for _, n := range [3]int{p.seconds(), p.best[0], p.best[1]} {
		b = binary.LittleEndian.AppendUint32(b, uint32(n))
	}
	b = binary.LittleEndian.AppendUint64(b, p.seed)
	return p.table.game.Append(b)
}

// decode takes over what encode wrote and returns the game, or nil if there is
// anything wrong with it.
func (p *Page) decode(b []byte) *klondike.Game {
	if len(b) < saveHead || b[0] != version {
		return nil
	}
	var n [3]int
	for i := range n {
		v := binary.LittleEndian.Uint32(b[1+4*i:])
		if v > 1<<30 {
			return nil
		}
		n[i] = int(v)
	}
	g := klondike.Restore(b[saveHead:])
	if g == nil {
		return nil
	}
	p.played, p.best = time.Duration(n[0])*time.Second, [2]int{n[1], n[2]}
	p.seed = binary.LittleEndian.Uint64(b[13:])
	p.started = g.Moves > 0 || n[0] > 0
	return g
}
