package board

import (
	"math/rand/v2"
	"testing"
)

func TestLines(t *testing.T) {
	for _, c := range []struct {
		from, to [4]uint8
		score    uint32
	}{
		{[4]uint8{0, 0, 0, 1}, [4]uint8{1, 0, 0, 0}, 0},
		{[4]uint8{1, 0, 0, 1}, [4]uint8{2, 0, 0, 0}, 4},
		{[4]uint8{1, 1, 1, 0}, [4]uint8{2, 1, 0, 0}, 4}, // the first two
		{[4]uint8{1, 1, 1, 1}, [4]uint8{2, 2, 0, 0}, 8}, // not a single 8
		{[4]uint8{1, 1, 2, 0}, [4]uint8{2, 2, 0, 0}, 4}, // a new tile doesn't merge again
		{[4]uint8{2, 1, 1, 0}, [4]uint8{2, 2, 0, 0}, 4},
		{[4]uint8{1, 2, 1, 0}, [4]uint8{1, 2, 1, 0}, 0}, // no move
		{[4]uint8{1, 0, 2, 1}, [4]uint8{1, 2, 1, 0}, 0}, // something between
		{[4]uint8{10, 0, 10, 3}, [4]uint8{11, 3, 0, 0}, 2048},
		{[4]uint8{17, 17, 0, 0}, [4]uint8{17, 17, 0, 0}, 0},
		{[4]uint8{0, 0, 0, 0}, [4]uint8{0, 0, 0, 0}, 0},
	} {
		for d := Left; d <= Down; d++ {
			for n := range 4 {
				g := &Game{}
				var want Cells
				for i, at := range line(d, n) {
					g.Cells[at], want[at] = c.from[i], c.to[i]
				}
				before := g.Cells
				s, moved := g.Move(d)
				if g.Cells != want || g.Score != c.score || moved != (c.from != c.to) || moved != g.Moves() {
					t.Errorf("%v to %d: %v, score %d, %v", c.from, d, g.Cells, g.Score, moved)
				}
				if !moved {
					continue
				}
				// Following the tiles gives the same.
				var sum [16]int
				for i, tile := range before {
					if tile > 0 {
						sum[s.To[i]] += 1 << tile
					}
				}
				for i, tile := range want {
					if tile > 0 != (sum[i] > 0) || tile > 0 && sum[i] != 1<<tile {
						t.Errorf("%v to %d: the slide shows %v", c.from, d, sum)
					}
				}
			}
		}
	}
}

func TestMergedCells(t *testing.T) {
	g := &Game{Cells: Cells{1, 1, 3, 3}}
	if s, _ := g.Move(Right); !s.Merged[2] || !s.Merged[3] || s.Merged[0] || s.To[0] != 2 || s.To[2] != 3 {
		t.Error(s)
	}
}

func TestAdd(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 1))
	fours, places := 0, [16]int{}
	for range 16000 {
		g := &Game{}
		at := g.Add(random.Uint64())
		places[at]++
		if g.Cells[at] == 2 {
			fours++
		}
	}
	if fours < 1450 || fours > 1750 {
		t.Error(fours, "fours in 16000")
	}
	for i, n := range places {
		if n < 850 || n > 1150 {
			t.Error("place", i, n, "times")
		}
	}
	g := New(12345678901234567)
	for n := 2; n < 16; n++ {
		if at := g.Add(random.Uint64()); at < 0 {
			t.Fatal("full with", n)
		}
	}
	if g.Add(1) != -1 {
		t.Error("there was no room")
	}
}

func TestOverAndReached(t *testing.T) {
	g := &Game{Cells: Cells{
		1, 2, 1, 2,
		2, 1, 2, 1,
		1, 2, 1, 2,
		2, 1, 2, 3}}
	if !g.Over() || g.Reached() {
		t.Error("not over")
	}
	g.Cells[15] = 2
	if g.Over() {
		t.Error("two can still merge, in a row and a column")
	}
	g.Cells[15] = 0
	if g.Over() {
		t.Error("there is room")
	}
	g.Cells[0] = Goal
	if !g.Reached() {
		t.Error("2048 isn't noticed")
	}
	g.GoOn = true
	if g.Reached() {
		t.Error("noticed again")
	}
}

// TestPlay plays whole games, and takes moves back.
func TestPlay(t *testing.T) {
	random := rand.New(rand.NewPCG(7, 7))
	for range 200 {
		g := New(random.Uint64())
		var past []state
		for !g.Over() {
			was := state{g.Cells, g.Score}
			if _, moved := g.Move(Direction(random.IntN(4))); !moved {
				if g.Cells != was.cells || g.Score != was.score {
					t.Fatal("changed without a move")
				}
				continue
			}
			past = append(past, was)
			g.Add(random.Uint64())
			if h := Parse(g.Append(nil)); h == nil || h.Cells != g.Cells || h.Score != g.Score || h.n != g.n {
				t.Fatal("not the same after saving")
			}
		}
		g = Parse(g.Append(nil))
		for i := range min(undos, len(past)) {
			if want := past[len(past)-1-i]; !g.Undo() || g.Cells != want.cells || g.Score != want.score {
				t.Fatal("undo", i)
			}
		}
		if g.Undo() {
			t.Fatal("one more")
		}
	}
}

func TestDamaged(t *testing.T) {
	random := rand.New(rand.NewPCG(3, 4))
	g := New(1)
	for range 30 {
		g.Move(Direction(random.IntN(4)))
		g.Add(random.Uint64())
	}
	good := g.Append(nil)
	for n := range good {
		if h := Parse(good[:n]); h != nil && (n-1)%stateSize != 0 {
			t.Fatal("took", n, "bytes")
		}
	}
	for range 100000 {
		bad := append([]byte(nil), good...)
		bad[random.IntN(len(bad))] = byte(random.Uint32())
		if h := Parse(bad); h != nil {
			for d := range 4 {
				h.Move(Direction(d))
				h.Add(random.Uint64())
			}
			for h.Undo() {
			}
		}
	}
	for _, b := range [][]byte{nil, {1}, make([]byte, 21), make([]byte, 5000)} {
		if Parse(b) != nil {
			t.Error("took nonsense of", len(b))
		}
	}
}
