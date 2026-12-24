// Package mines has the rules of Minesweeper, without a screen.
package mines

import "math/rand/v2"

// State is how far a game is.
type State uint8

const (
	Ready State = iota // nothing opened yet, and no mines laid
	Playing
	Won
	Lost
)

// Cell is one square of the field.
type Cell struct {
	Mine, Open, Flag bool
	Near             uint8 // mines in the 8 cells around it
}

// Game is one round. Cells are numbered row after row.
type Game struct {
	Columns, Rows int
	Mines         int
	State         State
	Cells         []Cell

	flags  int
	closed int   // cells without a mine that are still to open
	todo   []int // for open; every cell is in it at most once
}

// New makes a field. There are always at least 9 cells without a mine, so
// that the first one and those around it can be free.
func New(columns, rows, mines int) *Game {
	n := columns * rows
	mines = max(min(mines, n-9), 1)
	return &Game{
		Columns: columns, Rows: rows, Mines: mines,
		Cells: make([]Cell, n), closed: n - mines, todo: make([]int, 0, n),
	}
}

// Left is the number of mines without a flag. It is negative with too many
// flags.
func (g *Game) Left() int { return g.Mines - g.flags }

// Over reports whether the game is won or lost.
func (g *Game) Over() bool { return g.State >= Won }

// around returns the cells next to cell i, of which there are n.
func (g *Game) around(i int) (cells [8]int, n int) {
	x, y := i%g.Columns, i/g.Columns
	for cy := max(y-1, 0); cy <= min(y+1, g.Rows-1); cy++ {
		for cx := max(x-1, 0); cx <= min(x+1, g.Columns-1); cx++ {
			if c := cy*g.Columns + cx; c != i {
				cells[n] = c
				n++
			}
		}
	}
	return
}

// Flag puts a flag on a cell or takes it off.
func (g *Game) Flag(i int) {
	c := &g.Cells[i]
	if g.Over() || c.Open {
		return
	}
	c.Flag = !c.Flag
	if c.Flag {
		g.flags++
	} else {
		g.flags--
	}
}

// Dig opens a cell. On a number that has all its flags, it opens the other
// cells around it. The first Dig lays the mines, elsewhere; the same seed
// lays them in the same places.
func (g *Game) Dig(i int, seed uint64) {
	c := &g.Cells[i]
	if g.Over() || c.Flag {
		return
	}
	if g.State == Ready {
		g.lay(i, seed)
		g.State = Playing
	}
	if !c.Open {
		g.open(i)
		return
	}
	cells, n := g.around(i)
	flags := 0
	for _, o := range cells[:n] {
		if g.Cells[o].Flag {
			flags++
		}
	}
	if flags != int(c.Near) {
		return
	}
	for _, o := range cells[:n] {
		if !g.Over() && !g.Cells[o].Flag {
			g.open(o)
		}
	}
}

// lay hides the mines, but none at first or next to it.
func (g *Game) lay(first int, seed uint64) {
	random := rand.New(rand.NewPCG(seed, 0))
	free, n := g.around(first)
	taken := func(i int) bool {
		for _, f := range free[:n] {
			if f == i {
				return true
			}
		}
		return i == first || g.Cells[i].Mine
	}
	for range g.Mines {
		i := random.IntN(len(g.Cells))
		for taken(i) {
			i = random.IntN(len(g.Cells))
		}
		g.Cells[i].Mine = true
		cells, n := g.around(i)
		for _, o := range cells[:n] {
			g.Cells[o].Near++
		}
	}
}

// open opens a cell, and if no mine is near, all around it, and so on. It
// keeps a list of cells instead of calling itself, because stacks are small on
// the board.
func (g *Game) open(i int) {
	if g.Cells[i].Open {
		return
	}
	if g.Cells[i].Mine {
		g.Cells[i].Open = true // the one that went off
		g.State = Lost
		return
	}
	g.reveal(i)
	g.todo = append(g.todo[:0], i)
	for at := 0; at < len(g.todo); at++ {
		if g.Cells[g.todo[at]].Near > 0 {
			continue
		}
		cells, n := g.around(g.todo[at])
		for _, o := range cells[:n] {
			if c := &g.Cells[o]; !c.Open && !c.Flag {
				g.reveal(o)
				g.todo = append(g.todo, o)
			}
		}
	}
	if g.closed == 0 {
		g.State, g.flags = Won, g.Mines
		for i := range g.Cells {
			g.Cells[i].Flag = g.Cells[i].Mine
		}
	}
}

func (g *Game) reveal(i int) {
	g.Cells[i].Open = true
	g.closed--
}
