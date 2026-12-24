// Package board has the rules of 2048, without a screen.
package board

import "encoding/binary"

// Direction is where the tiles slide.
type Direction uint8

const (
	Left Direction = iota
	Right
	Up
	Down
)

// Goal is the tile that one plays for, 2048.
const Goal = 11

const (
	biggest = 17 // 2 to the power of 17 is the highest tile possible
	undos   = 20
)

// Cells are the 16 places, row after row. A tile is stored as its power of 2,
// so 3 is an 8; 0 is empty.
type Cells [16]uint8

type state struct {
	cells Cells
	score uint32
}

// Game is one round.
type Game struct {
	Cells Cells
	Score uint32
	// GoOn is set by who wants to play on after 2048.
	GoOn bool

	past [undos]state // before each of the last moves
	n    int
}

// Slide tells what a move did, for showing it.
type Slide struct {
	To     [16]uint8 // where the tile of each cell went
	Merged [16]bool  // cells in which two tiles became one
}

// New begins with two tiles. random is any number.
func New(random uint64) *Game {
	g := &Game{}
	g.Add(random)
	g.Add(random >> 32)
	return g
}

// Add puts a 2, or sometimes a 4, into an empty cell. It uses the lower 32
// bits of random. It returns the cell, or -1 if there is none.
func (g *Game) Add(random uint64) int {
	free := 0
	for _, c := range g.Cells {
		if c == 0 {
			free++
		}
	}
	if free == 0 {
		return -1
	}
	at := int(random&0xFFFF) % free
	for i, c := range g.Cells {
		if c > 0 {
			continue
		}
		if at == 0 {
			g.Cells[i] = 1
			if (random>>16&0xFFFF)%10 == 0 {
				g.Cells[i] = 2
			}
			return i
		}
		at--
	}
	return -1
}

// line returns the four cells of a row or column, beginning at the side that
// the tiles slide to.
func line(d Direction, n int) [4]int {
	switch d {
	case Left:
		return [4]int{4 * n, 4*n + 1, 4*n + 2, 4*n + 3}
	case Right:
		return [4]int{4*n + 3, 4*n + 2, 4*n + 1, 4 * n}
	case Up:
		return [4]int{n, n + 4, n + 8, n + 12}
	}
	return [4]int{n + 12, n + 8, n + 4, n}
}

// Move slides all tiles. Two equal ones that meet become one, but only once in
// a move. It returns false if nothing could move. The new tile is up to Add.
func (g *Game) Move(d Direction) (s Slide, moved bool) {
	before := state{g.Cells, g.Score}
	var after Cells
	for n := range 4 {
		l := line(d, n)
		to := 0        // the next free place in the line
		var last uint8 // the tile before that, if it can still merge
		for _, from := range l {
			tile := g.Cells[from]
			if tile == 0 {
				continue
			}
			if tile == last && tile < biggest {
				at := l[to-1]
				after[at]++
				g.Score += 1 << after[at]
				s.To[from], s.Merged[at] = uint8(at), true
				last = 0
				continue
			}
			after[l[to]] = tile
			s.To[from] = uint8(l[to])
			last = tile
			to++
		}
	}
	if after == g.Cells {
		return Slide{}, false
	}
	g.Cells = after
	if g.n == undos {
		copy(g.past[:], g.past[1:])
		g.n--
	}
	g.past[g.n] = before
	g.n++
	return s, true
}

// Moves reports whether anything was moved yet.
func (g *Game) Moves() bool { return g.n > 0 }

// Undo goes back to before the last move, for up to 20 moves.
func (g *Game) Undo() bool {
	if g.n == 0 {
		return false
	}
	g.n--
	g.Cells, g.Score = g.past[g.n].cells, g.past[g.n].score
	return true
}

// Reached reports whether 2048 is there and nobody has said yet whether to go
// on.
func (g *Game) Reached() bool {
	if g.GoOn {
		return false
	}
	for _, c := range g.Cells {
		if c >= Goal {
			return true
		}
	}
	return false
}

// Over reports whether no move is possible.
func (g *Game) Over() bool {
	for i, c := range g.Cells {
		if c == 0 || i%4 < 3 && c == g.Cells[i+1] && c < biggest || i < 12 && c == g.Cells[i+4] && c < biggest {
			return false
		}
	}
	return true
}

const stateSize = 16 + 4

// MaxSize is the most that Append adds.
const MaxSize = 1 + (undos+1)*stateSize

// Append adds the game to b, to be saved.
func (g *Game) Append(b []byte) []byte {
	goOn := byte(0)
	if g.GoOn {
		goOn = 1
	}
	b = append(b, goOn)
	b = append(b, g.Cells[:]...)
	b = binary.LittleEndian.AppendUint32(b, g.Score)
	for i := range g.n {
		b = append(b, g.past[i].cells[:]...)
		b = binary.LittleEndian.AppendUint32(b, g.past[i].score)
	}
	return b
}

// Parse reads what Append wrote. It returns nil if b can't be from that.
func Parse(b []byte) *Game {
	if len(b) < 1+stateSize || len(b) > MaxSize || (len(b)-1)%stateSize != 0 || b[0] > 1 {
		return nil
	}
	g := &Game{GoOn: b[0] == 1}
	for i := 1; i < len(b); i += stateSize {
		s := state{Cells(b[i:][:16]), binary.LittleEndian.Uint32(b[i+16:])}
		if s.cells == (Cells{}) {
			return nil
		}
		for _, c := range s.cells {
			if c > biggest {
				return nil
			}
		}
		if i == 1 {
			g.Cells, g.Score = s.cells, s.score
		} else {
			g.past[g.n] = s
			g.n++
		}
	}
	return g
}
