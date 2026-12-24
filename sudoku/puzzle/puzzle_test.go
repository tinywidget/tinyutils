package puzzle

import (
	"math/rand/v2"
	"testing"

	"tinyutils/sudoku/solver"
)

func grid(g *Game) (to solver.Grid) {
	for i, c := range g.Cells {
		to[i] = c.Digit
	}
	return
}

func solve(t *testing.T, g *Game) (to solver.Grid) {
	t.Helper()
	if n := solver.Solutions(grid(g), 2, nil, &to); n != 1 {
		t.Fatalf("%d solutions: %v", n, grid(g))
	}
	return
}

// TestSeeds checks every stored puzzle.
func TestSeeds(t *testing.T) {
	for l, s := range seeds {
		if len(s) != 100*81 {
			t.Fatal(l, len(s))
		}
		for ; s != ""; s = s[81:] {
			g := solver.Parse(s[:81])
			if n := solver.Solutions(g, 2, nil, nil); n != 1 {
				t.Error(l, n, "solutions:", s[:81])
			}
			if n := solver.Grade(g); n != l+1 {
				t.Error("level", l, "has grade", n, s[:81])
			}
		}
	}
}

// TestNew makes many puzzles. Each has one solution and is as hard as its
// level says, and all differ.
func TestNew(t *testing.T) {
	seen := map[solver.Grid]bool{}
	for l := range Levels {
		for seed := range uint64(3000) {
			g := New(l, seed)
			solve(t, g)
			if seed < 300 && solver.Grade(grid(g)) != int(l)+1 {
				t.Error("level", l, "seed", seed, "has grade", solver.Grade(grid(g)))
			}
			if seen[grid(g)] {
				t.Error("level", l, "seed", seed, "was there before")
			}
			seen[grid(g)] = true
		}
	}
	if *New(Hard, 5) != *New(Hard, 5) {
		t.Error("one seed, two puzzles")
	}
}

// TestSolver checks the solver itself, on grids with a known answer.
func TestSolver(t *testing.T) {
	var g solver.Grid
	if n := solver.Solutions(g, 50, nil, nil); n != 50 {
		t.Error("empty grid:", n)
	}
	g[0], g[1] = 5, 5
	if n := solver.Solutions(g, 2, nil, nil); n != 0 {
		t.Error("two fives in a row:", n)
	}
	// Four cells of a solved grid where two digits can be swapped.
	g = solver.Parse("123456789456789123789123456231564897564897231897231564312645978645978312978312645")
	if n := solver.Solutions(g, 9, nil, nil); n != 1 {
		t.Fatal("full grid:", n)
	}
	g[0], g[1], g[2], g[27], g[28], g[29], g[54], g[55], g[56] = 0, 0, 0, 0, 0, 0, 0, 0, 0
	if n := solver.Solutions(g, 9, nil, nil); n < 2 {
		t.Error("three rows of a swap:", n)
	}
}

func (g *Game) empty(t *testing.T) int {
	for i, c := range g.Cells {
		if c.Digit == 0 {
			return i
		}
	}
	t.Fatal("full")
	return 0
}

func TestPutAndUndo(t *testing.T) {
	for seed := range uint64(20) {
		g := New(Medium, seed)
		start, answer := g.Cells, solve(t, g)
		at := g.empty(t)
		d := int(answer[at])
		given := 0
		for !g.Cells[given].Given {
			given++
		}
		if g.Put(given, 1) || g.Note(given, 1) || g.Erase(given) || g.CanUndo() || g.Undo() != -1 {
			t.Fatal("changed a clue")
		}
		// Notes everywhere, and then a digit that rules some out.
		for i := range g.Cells {
			g.Note(i, d)
			g.Note(i, d%9+1)
		}
		noted := g.Cells
		left := g.Left(d)
		if !g.Put(at, d) || g.Left(d) != left-1 || g.Conflicts() != [81]bool{} {
			t.Fatal("the right digit is wrong")
		}
		for i, c := range g.Cells {
			has := c.Notes>>(d-1)&1 != 0
			if noted[i].Digit == 0 && has == Sees(i, at) {
				t.Fatal("cell", i, "has note:", has)
			}
		}
		if g.Undo() != at || g.Cells != noted {
			t.Fatal("undo didn't bring the notes back")
		}
		g.Put(at, d)
		if !g.Put(at, d) || g.Cells[at].Digit != 0 { // again takes it away
			t.Fatal("still there")
		}
		if !g.Put(at, 1) || !g.Put(at, 2) || !g.Erase(at) || g.Erase(at) {
			t.Fatal("not erased")
		}
		for g.CanUndo() {
			g.Undo()
		}
		if g.Cells != start {
			t.Fatal("undoing everything isn't the start")
		}
	}
}

func TestConflicts(t *testing.T) {
	g := &Game{}
	g.Cells[0].Digit = 4
	for i := range g.Cells {
		if i == 0 {
			continue
		}
		g.Cells[i].Digit = 4
		if c := g.Conflicts(); c[0] != Sees(0, i) || c[i] != Sees(0, i) || c[80] && i != 80 {
			t.Error(i, c[0])
		}
		g.Cells[i].Digit = 0
	}
	n := 0
	for i := range 81 {
		if i != 40 && Sees(40, i) {
			n++
		}
	}
	if n != 20 {
		t.Error("a cell sees", n)
	}
}

func TestSolve(t *testing.T) {
	g := New(Hard, 1)
	answer := solve(t, g)
	for i := range g.Cells {
		if g.Solved() {
			t.Fatal("too early")
		}
		g.Put(i, int(answer[i]))
	}
	if !g.Solved() {
		t.Fatal("not solved")
	}
	if g.CanUndo() || g.Undo() != -1 || g.Erase(g.lastPut()) || !g.Solved() {
		t.Error("changed after the end")
	}
}

func (g *Game) lastPut() int { return int(g.steps[g.n-1].cell) }

// TestManySteps goes on for so long that the first steps are forgotten.
func TestManySteps(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	g := New(Easy, 3)
	var before [][81]Cell
	for range 5000 {
		was, i, d := g.Cells, random.IntN(81), 1+random.IntN(9)
		changed := false
		switch random.IntN(5) {
		case 0:
			changed = g.Put(i, d)
		case 1:
			changed = g.Erase(i)
		default:
			changed = g.Note(i, d)
		}
		if changed {
			before = append(before, was)
		}
		if h := Parse(g.Append(nil)); h == nil || h.Cells != g.Cells || h.n != g.n || h.steps[0] != g.steps[0] {
			t.Fatal("not the same after saving")
		}
	}
	undone := 0
	for g.CanUndo() {
		undone++
		g.Undo()
		if g.Cells != before[len(before)-undone] {
			t.Fatal("undo", undone)
		}
	}
	if undone < 50 {
		t.Error("only", undone, "could be undone")
	}
}

func TestDamaged(t *testing.T) {
	random := rand.New(rand.NewPCG(3, 4))
	g := New(Hard, 9)
	for i := range g.Cells {
		g.Note(i, 3)
		g.Put(i, 1+i%9)
	}
	good := g.Append(nil)
	if len(good) > MaxSize || Parse(good) == nil {
		t.Fatal(len(good))
	}
	for n := range good {
		if h := Parse(good[:n]); h != nil && (n-244)%4 != 0 {
			t.Fatal("took", n, "bytes")
		}
	}
	for range 100000 {
		bad := append([]byte(nil), good...)
		for range 1 + random.IntN(4) {
			bad[random.IntN(len(bad))] = byte(random.Uint32())
		}
		if h := Parse(bad); h != nil { // then it has to be usable
			h.Conflicts()
			for h.Undo() >= 0 {
			}
			h.Put(80, 9)
			h.Append(nil)
		}
	}
	for _, b := range [][]byte{nil, {}, {9}, make([]byte, 244), make([]byte, 5000)} {
		if Parse(b) != nil {
			t.Error("took nonsense of", len(b))
		}
	}
}

func BenchmarkNew(b *testing.B) {
	b.ReportAllocs()
	for i := range b.N {
		New(Hard, uint64(i))
	}
}

func BenchmarkPut(b *testing.B) {
	g := New(Hard, 1)
	at := 0
	for g.Cells[at].Given {
		at++
	}
	for i := range b.N {
		g.Put(at, 1+i%9)
	}
}
