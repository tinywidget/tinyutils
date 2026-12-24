// Package ui is the page that Minesweeper is played on.
package ui

import (
	"strconv"
	"time"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"
	"github.com/tinywidget/tinywidget/paint/icons"

	"tinyutils/look"
	"tinyutils/minesweeper/mines"
)

// level is how hard a game is. Its size depends on the screen, so that a
// finger always fits a cell.
type level struct {
	name    string
	smaller int // columns and rows less than there is room for
	percent int // of the cells have a mine
	best    int // in seconds, or 0
}

// Page is the whole app.
type Page struct {
	tw.Scaffold
	field  *field
	levels [3]level
	level  *level

	// The clock goes from the first dig, but not while nobody sees the game.
	app     *tw.App
	frames  look.Frames
	going   bool
	began   time.Time     // when it last started to go
	played  time.Duration // before that
	seconds int

	left, clock, message *tw.Value[string]
	playing, over        *tw.Value[bool]
	mode                 look.Choice // of what a tap does
	levelButton          tw.TextButton
}

// New builds the app, with a game of medium difficulty.
func New() *Page {
	p := &Page{
		levels: [3]level{
			{name: "Easy", smaller: 2, percent: 12},
			{name: "Medium", smaller: 1, percent: 15},
			{name: "Hard", smaller: 0, percent: 19},
		},
		left: tw.NewValue(""), clock: tw.NewValue(""), message: tw.NewValue(""),
		playing: tw.NewValue(true), over: tw.NewValue(false),
	}
	p.level = &p.levels[1]
	p.levelButton.OnPressed = p.chooseLevel
	p.mode.Labels, p.mode.Icons = [2]string{"Dig", "Flag"}, [2]*paint.Icon{shovelIcon, flagIcon}
	p.frames.Each = p.tick
	p.field = &field{onTap: p.tap, onHold: p.flag, onRoom: p.newGame}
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
				&tw.Icon{Icon: mineIcon},
				&tw.SizedBox{Width: t.Px(8)},
				&tw.SizedBox{Width: t.Px(60), Child: &tw.Text{Value: p.left, Style: tw.TitleLarge}},
				&tw.Expanded{Child: &p.levelButton},
				&tw.Text{Value: p.clock, Style: tw.TitleLarge},
				&look.ThemeButton{},
			}},
			&tw.Expanded{Child: p.field},
			&tw.SizedBox{Height: t.ButtonHeight, Child: &tw.Column{Children: []tw.Widget{
				&tw.Visibility{Visible: p.playing, Child: &tw.Row{Children: []tw.Widget{
					&tw.SizedBox{Width: t.Px(8)},
					&tw.Expanded{Child: &p.mode},
					&tw.IconButton{Icon: icons.Refresh, OnPressed: p.newGame},
				}}},
				&tw.Visibility{Visible: p.over, Child: &tw.Row{Children: []tw.Widget{
					&tw.SizedBox{Width: t.Px(16)},
					&tw.Expanded{Child: &tw.Text{Value: p.message, MaxLines: 2}},
					&tw.FilledButton{Label: "New game", OnPressed: p.newGame},
					&tw.SizedBox{Width: t.Px(4)},
				}}},
			}}},
		},
	}}
}

// size is the size of a level's field, and how many mines are in it.
func (p *Page) size(l *level) (columns, rows, mined int) {
	columns, rows = p.field.columns-l.smaller, p.field.rows-l.smaller
	return columns, rows, (columns*rows*l.percent + 50) / 100
}

func (p *Page) newGame() {
	p.field.show(mines.New(p.size(p.level)))
	p.going, p.played, p.seconds = false, 0, 0
	p.levelButton.Label = p.level.name
	p.levelButton.MarkLayout()
	p.mode.Choose(0)
	p.refresh()
}

// refresh shows what changed in the game.
func (p *Page) refresh() {
	p.field.refresh()
	g := p.field.game
	p.left.Set(strconv.Itoa(g.Left()))
	p.clock.Set(minutes(p.seconds))
	p.playing.Set(!g.Over())
	p.over.Set(g.Over())
}

// tap is a short touch of a cell.
func (p *Page) tap(i int) {
	g := p.field.game
	if p.mode.Chosen == 1 && !g.Cells[i].Open {
		p.flag(i)
		return
	}
	if g.Over() {
		return
	}
	now := p.app.Clock()
	g.Dig(i, uint64(now.UnixNano())) // when someone taps is random enough
	p.Resume()
	p.keepTime(now)
	switch g.State {
	case mines.Lost:
		p.message.Set("Boom!\nThat was a mine.")
	case mines.Won:
		s := "You won in " + minutes(p.seconds) + "."
		if l := p.level; l.best == 0 || p.seconds < l.best {
			l.best = max(p.seconds, 1)
			s += "\nBest time!"
		}
		p.message.Set(s)
	}
	p.refresh()
}

func (p *Page) flag(i int) {
	p.field.game.Flag(i)
	p.refresh()
}

// Mount runs when the page is shown, for the first time or again.
func (p *Page) Mount() {
	p.app = p.App()
	p.Resume()
}

// Unmount runs when it has gone.
func (p *Page) Unmount() { p.Pause() }

// Resume lets the clock go, if a game is being played.
func (p *Page) Resume() {
	if g := p.field.game; !p.going && g != nil && g.State == mines.Playing {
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
	}
}

func (p *Page) keepTime(now time.Time) {
	if p.going {
		p.seconds = int((p.played + now.Sub(p.began)) / time.Second)
	}
}

// tick moves the clock on while a game is played.
func (p *Page) tick(now time.Time) bool {
	if !p.going || p.field.game.State != mines.Playing {
		return false
	}
	before := p.seconds
	if p.keepTime(now); p.seconds != before {
		p.clock.Set(minutes(p.seconds))
	}
	return true
}

// Clock is the time played, such as 1:15.
func (p *Page) Clock() string { return p.clock.Get() }

// minutes writes 75 seconds as 1:15.
func minutes(s int) string {
	s = min(s, 99*60+59)
	return strconv.Itoa(s/60) + ":" + strconv.Itoa(s/10%6) + strconv.Itoa(s%10)
}

// chooseLevel asks which level to play next.
func (p *Page) chooseLevel() {
	rows := &tw.Column{MainAxisSize: tw.MainAxisMin, CrossAxisAlignment: tw.CrossAxisStretch}
	for i := range p.levels {
		rows.Children = append(rows.Children, p.levelTile(&p.levels[i]))
	}
	p.App().ShowDialog(&tw.AlertDialog{
		Title: "New game", Content: rows,
		Actions: []tw.Widget{&tw.TextButton{Label: "Cancel", OnPressed: p.App().Pop}},
	})
}

func (p *Page) levelTile(l *level) *tw.ListTile {
	columns, rows, mined := p.size(l)
	best := "No time yet"
	if l.best > 0 {
		best = "Best " + minutes(l.best)
	}
	return &tw.ListTile{
		Title:    l.name,
		Subtitle: strconv.Itoa(columns) + " × " + strconv.Itoa(rows) + ", " + strconv.Itoa(mined) + " mines",
		Trailing: &tw.Text{Data: best, Style: tw.BodySmall},
		OnTap: func() {
			p.App().Pop()
			p.level = l
			p.newGame()
		},
	}
}
