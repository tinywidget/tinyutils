package mines

import (
	"math/rand/v2"
	"strings"
	"testing"
)

// field makes a game that has begun, from a picture with * for mines.
func field(rows ...string) *Game {
	g := New(len(rows[0]), len(rows), 1)
	g.State, g.Mines = Playing, 0
	for i, r := range strings.Join(rows, "") {
		if r == '*' {
			g.Cells[i].Mine = true
			g.Mines++
			cells, n := g.around(i)
			for _, o := range cells[:n] {
				g.Cells[o].Near++
			}
		}
	}
	g.closed = len(g.Cells) - g.Mines
	return g
}

// show is what the player sees.
func show(g *Game) string {
	var b strings.Builder
	for i, c := range g.Cells {
		if i > 0 && i%g.Columns == 0 {
			b.WriteByte('/')
		}
		switch {
		case c.Flag:
			b.WriteByte('F')
		case !c.Open:
			b.WriteByte('#')
		case c.Mine:
			b.WriteByte('*')
		default:
			b.WriteByte('0' + c.Near)
		}
	}
	return b.String()
}

func want(t *testing.T, g *Game, field string, state State) {
	t.Helper()
	if s := show(g); s != field || g.State != state {
		t.Errorf("%s, state %d; want %s, %d", s, g.State, field, state)
	}
}

func TestFlood(t *testing.T) {
	g := field(
		"....*",
		".....",
		"*....",
		".....")
	g.Dig(2, 0)
	want(t, g, "0001#/11011/#1000/#1000", Playing)
	g.Dig(15, 0)
	want(t, g, "0001F/11011/F1000/11000", Won)
	if g.Left() != 0 {
		t.Error(g.Left(), "left")
	}
	g.Flag(4)
	g.Dig(4, 0)
	want(t, g, "0001F/11011/F1000/11000", Won)
}

func TestFlagStopsFlood(t *testing.T) {
	g := field("....", "....", "...*")
	g.Flag(1)
	g.Dig(1, 0) // a flag protects
	want(t, g, "#F##/####/####", Playing)
	g.Dig(0, 0)
	want(t, g, "0F00/0011/001#", Playing)
	g.Flag(1)
	g.Dig(1, 0)
	want(t, g, "0000/0011/001F", Won)
}

func TestNeighbours(t *testing.T) {
	g := field("*..", "...", "..*")
	g.Dig(4, 0)
	want(t, g, "###/#2#/###", Playing)
	g.Dig(4, 0) // no flags yet
	want(t, g, "###/#2#/###", Playing)
	g.Flag(0)
	g.Dig(4, 0)
	want(t, g, "F##/#2#/###", Playing)
	g.Flag(8)
	g.Dig(4, 0)
	want(t, g, "F10/121/01F", Won)

	g = field("*..", "...", "..*")
	g.Dig(4, 0)
	g.Flag(0)
	g.Flag(1) // wrong
	g.Dig(4, 0)
	if g.State != Lost {
		t.Error("a wrong flag did no harm")
	}
	before := show(g)
	g.Flag(2)
	g.Dig(3, 0)
	want(t, g, before, Lost)
}

func TestLeft(t *testing.T) {
	g := New(5, 5, 2)
	for i := range 3 {
		g.Flag(i)
	}
	if g.Left() != -1 || g.State != Ready {
		t.Error(g.Left(), g.State)
	}
	g.Flag(0)
	if g.Left() != 0 {
		t.Error(g.Left())
	}
}

// TestFirstDig starts many games, at every place.
func TestFirstDig(t *testing.T) {
	for seed := range uint64(300) {
		for _, size := range [][3]int{{8, 10, 15}, {5, 6, 4}, {4, 4, 99}, {30, 16, 99}} {
			g := New(size[0], size[1], size[2])
			first := int(seed) % len(g.Cells)
			g.Dig(first, seed)
			if g.Cells[first].Near != 0 || !g.Cells[first].Open || g.State == Lost {
				t.Fatal(size, seed, show(g))
			}
			mines := 0
			for i, c := range g.Cells {
				if c.Mine {
					mines++
				}
				cells, n := g.around(i)
				near := 0
				for _, o := range cells[:n] {
					if g.Cells[o].Mine {
						near++
					}
				}
				if near != int(c.Near) {
					t.Fatal(i, near, c.Near)
				}
			}
			if mines != g.Mines {
				t.Fatal(mines, g.Mines)
			}
		}
	}
	if a, b := New(8, 10, 15), New(8, 10, 15); true {
		a.Dig(0, 1)
		b.Dig(0, 2)
		if show(a) == show(b) {
			t.Error("two seeds, one field")
		}
	}
}

// TestLargest opens a field with a single mine at once. The list of cells to
// do never grows, so this needs no memory, and no deep stack.
func TestLargest(t *testing.T) {
	g := New(100, 100, 1)
	g.lay(5050, 0)
	g.State = Playing
	if n := testing.AllocsPerRun(1, func() { g.Dig(5050, 0) }); n != 0 {
		t.Errorf("%v allocations", n)
	}
	if g.State != Won || cap(g.todo) != len(g.Cells) {
		t.Error(g.State, g.closed, cap(g.todo))
	}
}

// TestPlay plays whole games by looking at the mines.
func TestPlay(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 1))
	for seed := range uint64(500) {
		g := New(8, 10, 15)
		for !g.Over() {
			i := random.IntN(len(g.Cells))
			if c := g.Cells[i]; c.Mine && !c.Flag {
				g.Flag(i)
			} else if !c.Mine {
				g.Dig(i, seed)
			}
		}
		if g.State != Won || g.Left() != 0 || strings.Contains(show(g), "#") {
			t.Fatal(show(g))
		}
	}
}
