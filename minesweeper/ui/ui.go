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

	began   time.Time // of the first dig
	seconds int
	ticker  func() // tick; kept, because making it takes memory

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
	p.ticker = p.tick
	p.field = &field{onTap: p.tap, onHold: p.flag, onRoom: p.newGame}
	p.Body = &tw.Builder{Builder: p.build}
	return p
}

func (p *Page) build(t *tw.Theme) tw.Widget {
	gap := &tw.SizedBox{Width: t.Px(8)}
	return &tw.Padding{Padding: tw.All(t.Px(4)), Child: &tw.Column{
		Spacing: t.Px(8),
		Children: []tw.Widget{
			&tw.Row{Children: []tw.Widget{
				gap,
				&tw.Expanded{Child: &tw.Row{Children: []tw.Widget{
					&tw.Icon{Icon: mineIcon},
					&tw.SizedBox{Width: t.Px(8)},
					&tw.Text{Value: p.left, Style: tw.TitleLarge},
				}}},
				&p.levelButton,
				&tw.Expanded{Child: &tw.Text{Value: p.clock, Style: tw.TitleLarge, TextAlign: tw.AlignRight}},
				look.ThemeButton(),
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
	p.seconds = 0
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
	now := p.App().Clock()
	first := g.State == mines.Ready
	g.Dig(i, uint64(now.UnixNano())) // when someone taps is random enough
	if first && g.State != mines.Ready {
		p.began = now
		p.App().Post(p.ticker)
	}
	p.keepTime()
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

func (p *Page) keepTime() {
	if p.field.game.State != mines.Ready {
		p.seconds = int(p.App().Clock().Sub(p.began) / time.Second)
	}
}

// tick moves the clock on. While a game is played it asks to be called again
// in the next frame.
func (p *Page) tick() {
	if p.field.game.State != mines.Playing {
		return
	}
	p.App().Post(p.ticker)
	before := p.seconds
	if p.keepTime(); p.seconds != before {
		p.clock.Set(minutes(p.seconds))
	}
}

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
