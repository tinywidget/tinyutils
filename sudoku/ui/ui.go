// Package ui is the page that Sudoku is played on.
package ui

import (
	"encoding/binary"
	"strconv"
	"time"

	tw "github.com/tinywidget/tinywidget"

	"tinyutils/keep"
	"tinyutils/look"
	"tinyutils/sudoku/puzzle"
)

var levels = [puzzle.Levels]string{"Easy", "Medium", "Hard"}

// Page is the whole app.
type Page struct {
	tw.Scaffold
	field *field
	pad   *pad
	noted bool               // the digits are for notes
	best  [puzzle.Levels]int // in seconds, or 0

	// The clock goes until the puzzle is solved, but not while nobody sees it.
	app     *tw.App
	frames  look.Frames
	going   bool
	began   time.Time     // when it last started to go; zero until the next frame
	played  time.Duration // before that
	seconds int

	clock, message *tw.Value[string]
	playing, over  *tw.Value[bool]
	levelButton    tw.TextButton

	save  func() []byte // encode; kept, because making it takes memory
	saved [headSize + puzzle.MaxSize]byte
}

// New builds the app, with the puzzle that was saved.
func New() *Page {
	p := &Page{
		clock: tw.NewValue(""), message: tw.NewValue(""),
		playing: tw.NewValue(true), over: tw.NewValue(false),
	}
	p.levelButton.OnPressed = p.chooseLevel
	p.frames.Each = p.tick
	p.save = p.encode
	p.field = &field{at: -1, onPick: p.showKeys}
	p.pad = newPad(p.press)
	p.decode(keep.Load(keep.Sudoku))
	p.Body = &tw.Builder{Builder: p.build}
	return p
}

func (p *Page) build(t *tw.Theme) tw.Widget {
	return &tw.Padding{Padding: tw.All(t.Px(4)), Child: &tw.Column{
		Spacing: t.Px(8),
		Children: []tw.Widget{
			&tw.Row{Children: []tw.Widget{
				&look.BackButton{},
				&tw.Expanded{Child: &p.levelButton},
				&tw.Text{Value: p.clock, Style: tw.TitleLarge},
				&look.ThemeButton{},
			}},
			p.field,
			&tw.Expanded{Child: &tw.Stack{Children: []tw.Widget{
				&tw.Visibility{Visible: p.playing, Child: p.pad},
				&tw.Visibility{Visible: p.over, Child: &tw.Center{Child: &tw.Column{
					MainAxisSize: tw.MainAxisMin, Spacing: t.Px(12),
					Children: []tw.Widget{
						&tw.Text{Value: p.message, TextAlign: tw.AlignCenter},
						&tw.FilledButton{Label: "New game", OnPressed: p.chooseLevel},
					},
				}}},
			}}},
		},
	}}
}

// Mount runs when the page is shown, for the first time or again.
func (p *Page) Mount() {
	p.app = p.App()
	if p.field.game == nil {
		p.newGame(puzzle.Medium)
	}
	p.clock.Set(clock(p.seconds))
	p.refresh()
	p.Resume()
}

// Unmount runs when it has gone.
func (p *Page) Unmount() {
	p.Pause()
	if p.seconds > 0 && !p.field.game.Solved() {
		keep.Later(keep.Sudoku, p.save) // for the time
	}
}

// Resume lets the clock go, if there is a puzzle to solve.
func (p *Page) Resume() {
	if !p.going && p.app != nil && !p.field.game.Solved() {
		p.going, p.began = true, time.Time{}
		p.frames.Start(p.app)
	}
}

// Pause stops the clock. The page does that by itself when it is closed;
// this is for when something else covers it.
func (p *Page) Pause() {
	if p.going {
		p.going = false
		if !p.began.IsZero() {
			p.played += p.app.Clock().Sub(p.began)
		}
		p.seconds = int(p.played / time.Second)
	}
}

// tick moves the clock on.
func (p *Page) tick(now time.Time) bool {
	if !p.going {
		return false
	}
	if p.began.IsZero() {
		p.began = now
	}
	if s := int((p.played + now.Sub(p.began)) / time.Second); s != p.seconds {
		p.seconds = s
		p.clock.Set(clock(s))
	}
	return true
}

// clock writes 75 seconds as 1:15.
func clock(s int) string {
	s = min(s, 100*3600-1)
	text := strconv.Itoa(s/60%60) + ":" + strconv.Itoa(s/10%6) + strconv.Itoa(s%10)
	if h := s / 3600; h > 0 {
		if s/60%60 < 10 {
			text = "0" + text
		}
		text = strconv.Itoa(h) + ":" + text
	}
	return text
}

func (p *Page) newGame(l puzzle.Level) {
	// When someone taps is random enough.
	p.field.game = puzzle.New(l, uint64(p.app.Clock().UnixNano()))
	p.field.at = -1
	p.noted = false
	p.going, p.played, p.seconds = false, 0, 0
	p.clock.Set(clock(0))
	p.levelButton.Label = levels[l]
	p.levelButton.MarkLayout()
}

// refresh shows what changed in the game.
func (p *Page) refresh() {
	p.field.refresh()
	p.showKeys()
	solved := p.field.game.Solved()
	if solved && p.message.Get() == "" { // it was saved like that
		p.message.Set("Solved in " + clock(p.seconds) + ".")
	}
	p.playing.Set(!solved)
	p.over.Set(solved)
}

func (p *Page) showKeys() {
	g := p.field.game
	free := false // the cell that was picked can be written in
	var c puzzle.Cell
	if p.field.at >= 0 {
		c = g.Cells[p.field.at]
		free = !c.Given
	}
	for i := range p.pad.keys {
		switch k := &p.pad.keys[i]; k.key {
		case undo:
			k.show(0, !g.CanUndo(), false)
		case erase:
			k.show(0, !free || c.Digit == 0 && c.Notes == 0, false)
		case notes:
			k.show(0, false, p.noted)
		default:
			left := g.Left(k.key)
			k.show(left, left == 0, false)
		}
	}
}

// press does what a key of the pad says.
func (p *Page) press(k int) {
	g, at := p.field.game, p.field.at
	changed := false
	switch {
	case k == notes:
		p.noted = !p.noted
		p.showKeys()
	case k == undo:
		if cell := g.Undo(); cell >= 0 {
			p.field.at = cell
			changed = true
		}
	case at < 0:
	case k == erase:
		changed = g.Erase(at)
	case p.noted:
		changed = g.Note(at, k)
	default:
		changed = g.Put(at, k)
	}
	if !changed {
		return
	}
	if g.Solved() {
		p.finish()
	}
	p.refresh()
	keep.Later(keep.Sudoku, p.save)
}

func (p *Page) finish() {
	p.Pause()
	p.clock.Set(clock(p.seconds))
	p.field.at = -1
	p.pad.lift() // it goes away under the finger
	text := "Solved in " + clock(p.seconds) + "."
	if best := &p.best[p.field.game.Level]; *best == 0 || p.seconds < *best {
		*best = max(p.seconds, 1)
		text += "\nBest time!"
	}
	p.message.Set(text)
}

// chooseLevel asks which puzzle to play next.
func (p *Page) chooseLevel() {
	rows := &tw.Column{MainAxisSize: tw.MainAxisMin, CrossAxisAlignment: tw.CrossAxisStretch}
	for l := range puzzle.Levels {
		rows.Children = append(rows.Children, p.levelTile(l))
	}
	d := &tw.AlertDialog{
		Title: "New game", Content: rows,
		Actions: []tw.Widget{&tw.TextButton{Label: "Cancel", OnPressed: p.app.Pop}},
	}
	if p.field.game.CanUndo() {
		d.Text = "This ends the game you are playing."
	}
	p.app.ShowDialog(d)
}

func (p *Page) levelTile(l puzzle.Level) *tw.ListTile {
	best := "No time yet"
	if p.best[l] > 0 {
		best = "Best " + clock(p.best[l])
	}
	return &tw.ListTile{
		Title: levels[l], Trailing: &tw.Text{Data: best, Style: tw.BodySmall},
		OnTap: func() {
			p.app.Pop()
			p.newGame(l)
			p.message.Set("")
			p.refresh()
			p.Resume()
			keep.Later(keep.Sudoku, p.save)
		},
	}
}

// Type plays with a PC's keyboard: digits, n for notes, u for undo, and
// w, a, s and d to go to another cell.
func (p *Page) Type(r rune) {
	if p.App() == nil || p.field.game.Solved() {
		return
	}
	at := p.field.at
	if at < 0 {
		at = 40
	}
	switch r {
	case '1', '2', '3', '4', '5', '6', '7', '8', '9':
		p.press(int(r - '0'))
	case '0', '\b', 0x7F:
		p.press(erase)
	case 'n', 'N':
		p.press(notes)
	case 'u', 'U':
		p.press(undo)
	case 'w', 'W':
		p.field.pick((at + 72) % 81)
	case 's', 'S':
		p.field.pick((at + 9) % 81)
	case 'a', 'A':
		p.field.pick(at/9*9 + (at+8)%9)
	case 'd', 'D':
		p.field.pick(at/9*9 + (at+1)%9)
	}
}

const (
	version  = 1
	headSize = 1 + 4 + 4*int(puzzle.Levels) // the version, the time, the best times
)

func (p *Page) encode() []byte {
	b := append(p.saved[:0], version)
	b = binary.LittleEndian.AppendUint32(b, uint32(p.seconds))
	for _, s := range p.best {
		b = binary.LittleEndian.AppendUint32(b, uint32(s))
	}
	return p.field.game.Append(b)
}

// decode leaves everything new if b is damaged.
func (p *Page) decode(b []byte) {
	if len(b) < headSize || b[0] != version {
		return
	}
	g := puzzle.Parse(b[headSize:])
	if g == nil {
		return
	}
	seconds := func(i int) int { return int(min(binary.LittleEndian.Uint32(b[1+4*i:]), 100*3600-1)) }
	p.seconds = seconds(0)
	p.played = time.Duration(p.seconds) * time.Second
	for l := range p.best {
		p.best[l] = seconds(1 + l)
	}
	p.field.game = g
	p.levelButton.Label = levels[g.Level]
}
