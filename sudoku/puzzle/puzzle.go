// Package puzzle has the rules of Sudoku, without a screen.
package puzzle

import (
	"encoding/binary"
	"math/rand/v2"
)

// Level is how hard a puzzle is.
type Level uint8

const (
	Easy   Level = iota // there is always a digit with one place in a box
	Medium              // one has to look at rows, columns and cells too
	Hard                // that isn't enough, but one never has to guess
	Levels
)

// Cell is one of the 81 cells.
type Cell struct {
	Digit uint8  // 0 is empty
	Given bool   // it belongs to the puzzle
	Notes uint16 // bit 0 is a 1; only in an empty cell
}

const (
	maxSteps = 200 // that can be undone
	allNotes = 1<<9 - 1
)

// step is what a cell was before a change.
type step struct {
	cell  uint8
	digit uint8
	notes uint16
	first bool // of the changes that go together
}

// Game is one puzzle. Cells are numbered row after row.
type Game struct {
	Level Level
	Cells [81]Cell

	steps [maxSteps]step
	n     int
}

// New makes a puzzle. There are a hundred of each level in the program, with
// one solution each. Swapping digits, rows and columns turns one into any of
// 9! x 6^8 x 2 others that look new and are just as hard, which takes no time
// and no memory. The same seed gives the same puzzle.
func New(l Level, seed uint64) *Game {
	random := rand.New(rand.NewPCG(seed, uint64(l)))
	from := seeds[l][random.IntN(len(seeds[l])/81)*81:][:81]
	rows, columns := lines(random), lines(random)
	digits := [9]uint8{1, 2, 3, 4, 5, 6, 7, 8, 9}
	random.Shuffle(9, func(i, j int) { digits[i], digits[j] = digits[j], digits[i] })
	turned := random.IntN(2) == 1

	g := &Game{Level: l}
	for i := range g.Cells {
		y, x := rows[i/9], columns[i%9]
		if turned {
			x, y = y, x
		}
		if c := from[9*y+x]; c != '.' {
			g.Cells[i] = Cell{Digit: digits[c-'1'], Given: true}
		}
	}
	return g
}

// lines shuffles 9 rows or columns so that those of a box stay together.
func lines(random *rand.Rand) (to [9]int) {
	boxes := three(random)
	for i, b := range boxes {
		for j, l := range three(random) {
			to[3*i+j] = 3*b + l
		}
	}
	return
}

func three(random *rand.Rand) [3]int {
	a := [3]int{0, 1, 2}
	for i := 2; i > 0; i-- {
		j := random.IntN(i + 1)
		a[i], a[j] = a[j], a[i]
	}
	return a
}

func box(i int) int { return i/27*3 + i%9/3 }

// Sees reports whether two cells share a row, a column or a box.
func Sees(a, b int) bool {
	return a/9 == b/9 || a%9 == b%9 || box(a) == box(b)
}

// Conflicts returns which cells have a digit that is there twice in a row, a
// column or a box.
func (g *Game) Conflicts() (wrong [81]bool) {
	// A bit for each digit. TinyGo would take memory for a bigger array.
	var once, twice [27]uint16
	for i, c := range g.Cells {
		for _, u := range units(i) {
			twice[u] |= once[u] & (1 << c.Digit)
			once[u] |= 1 << c.Digit
		}
	}
	for i, c := range g.Cells {
		for _, u := range units(i) {
			if c.Digit > 0 && twice[u]>>c.Digit&1 != 0 {
				wrong[i] = true
			}
		}
	}
	return
}

// units are the row, the column and the box of a cell, of 27 in total.
func units(i int) [3]int { return [3]int{i / 9, 9 + i%9, 18 + box(i)} }

// Left is how many of a digit are still to come.
func (g *Game) Left(digit int) int {
	n := 9
	for _, c := range g.Cells {
		if int(c.Digit) == digit {
			n--
		}
	}
	return max(n, 0)
}

// Solved reports whether every cell has the right digit.
func (g *Game) Solved() bool {
	for _, c := range g.Cells {
		if c.Digit == 0 {
			return false
		}
	}
	return g.Conflicts() == [81]bool{}
}

// Put writes a digit into a cell and takes it out of the notes that it rules
// out. The digit that is there already goes away instead. It returns whether
// anything changed.
func (g *Game) Put(i, digit int) bool {
	c := g.Cells[i]
	if c.Given || g.Solved() {
		return false
	}
	if int(c.Digit) == digit {
		return g.Erase(i)
	}
	g.change(i, uint8(digit), 0, true)
	bit := uint16(1) << (digit - 1)
	for j, o := range g.Cells {
		if o.Notes&bit != 0 && Sees(i, j) {
			g.change(j, 0, o.Notes&^bit, false)
		}
	}
	return true
}

// Note writes a small digit into an empty cell, or takes it out.
func (g *Game) Note(i, digit int) bool {
	c := g.Cells[i]
	if c.Digit > 0 {
		return false
	}
	g.change(i, 0, c.Notes^1<<(digit-1), true)
	return true
}

// Erase empties a cell.
func (g *Game) Erase(i int) bool {
	c := g.Cells[i]
	if c.Given || c.Digit == 0 && c.Notes == 0 || g.Solved() {
		return false
	}
	g.change(i, 0, 0, true)
	return true
}

func (g *Game) change(i int, digit uint8, notes uint16, first bool) {
	if g.n == maxSteps { // forget the oldest ones, in whole groups
		from := maxSteps / 4
		for from < g.n && !g.steps[from].first {
			from++
		}
		g.n = copy(g.steps[:], g.steps[from:g.n])
	}
	c := &g.Cells[i]
	g.steps[g.n] = step{uint8(i), c.Digit, c.Notes, first}
	g.n++
	c.Digit, c.Notes = digit, notes
}

// CanUndo reports whether there is something to undo.
func (g *Game) CanUndo() bool { return g.n > 0 && !g.Solved() }

// Undo takes back the last change. It returns the cell where that was, or -1.
func (g *Game) Undo() int {
	if !g.CanUndo() {
		return -1
	}
	for {
		g.n--
		s := g.steps[g.n]
		g.Cells[s.cell].Digit, g.Cells[s.cell].Notes = s.digit, s.notes
		if s.first {
			return int(s.cell)
		}
	}
}

const (
	given = 1 << 4 // on a digit
	first = 1 << 7 // on a cell's number
)

// MaxSize is the most that Append adds.
const MaxSize = 1 + 3*81 + 4*maxSteps

// Append adds the game to b, to be saved.
func (g *Game) Append(b []byte) []byte {
	b = append(b, byte(g.Level))
	for _, c := range g.Cells {
		if c.Given {
			c.Digit |= given
		}
		b = append(b, c.Digit)
		b = binary.LittleEndian.AppendUint16(b, c.Notes)
	}
	for _, s := range g.steps[:g.n] {
		if s.first {
			s.cell |= first
		}
		b = append(b, s.cell, s.digit)
		b = binary.LittleEndian.AppendUint16(b, s.notes)
	}
	return b
}

// Parse reads what Append wrote. It returns nil if b can't be from that.
func Parse(b []byte) *Game {
	const cells = 1 + 3*81
	if len(b) < cells || len(b) > MaxSize || (len(b)-cells)%4 != 0 || b[0] >= byte(Levels) {
		return nil
	}
	g := &Game{Level: Level(b[0]), n: (len(b) - cells) / 4}
	clues := 0
	for i := range g.Cells {
		at := b[1+3*i:]
		c := Cell{Digit: at[0] &^ given, Given: at[0]&given != 0, Notes: binary.LittleEndian.Uint16(at[1:])}
		if !valid(c) || c.Given && c.Digit == 0 {
			return nil
		}
		if c.Given {
			g.Cells[i] = c
			clues++
		}
	}
	// With fewer than 17 there is more than one solution.
	if clues < 17 || g.Conflicts() != [81]bool{} {
		return nil
	}
	for i := range g.Cells { // the rest may have mistakes
		if at := b[1+3*i:]; !g.Cells[i].Given {
			g.Cells[i] = Cell{Digit: at[0], Notes: binary.LittleEndian.Uint16(at[1:])}
		}
	}
	for i := range g.n {
		at := b[cells+4*i:]
		s := step{at[0] &^ first, at[1], binary.LittleEndian.Uint16(at[2:]), at[0]&first != 0}
		if s.cell >= 81 || g.Cells[s.cell].Given || !valid(Cell{Digit: s.digit, Notes: s.notes}) || i == 0 && !s.first {
			return nil
		}
		g.steps[i] = s
	}
	return g
}

func valid(c Cell) bool {
	return c.Digit <= 9 && c.Notes <= allNotes && (c.Digit == 0 || c.Notes == 0)
}
