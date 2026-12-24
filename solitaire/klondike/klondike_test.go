package klondike

import (
	"bytes"
	"math/rand/v2"
	"testing"
)

// check fails unless there are 52 different cards, lying as they may.
func check(t *testing.T, g *Game) {
	t.Helper()
	var seen uint64
	n := 0
	for p := range Piles {
		for _, c := range g.Cards(p) {
			seen |= 1 << c
			n++
		}
	}
	if n != Deck || seen != 1<<Deck-1 || !g.valid() {
		t.Fatalf("%d cards, %x, valid: %v", n, seen, g.valid())
	}
}

// piles is a game without its history.
func piles(g *Game) [Piles]pile {
	p := g.piles
	for i := range p {
		clear(p[i].cards[p[i].n:])
	}
	return p
}

func TestDeal(t *testing.T) {
	g := Deal(3, 1)
	check(t, g)
	for i := range Columns {
		if p := Column + Pile(i); len(g.Cards(p)) != i+1 || g.Down(p) != i {
			t.Error("column", i, len(g.Cards(p)), g.Down(p))
		}
	}
	if len(g.Cards(Stock)) != 24 || g.CanUndo() || g.Won() || g.CanFinish() {
		t.Error("a strange start")
	}
	if piles(g) != piles(Deal(1, 1)) || piles(g) == piles(Deal(3, 2)) {
		t.Error("the seed doesn't decide")
	}
}

func TestTurn(t *testing.T) {
	g := Deal(3, 5)
	start, top := piles(g), g.piles[Stock].top()
	g.Turn()
	if w := g.Cards(Waste); len(w) != 3 || w[0] != top || g.Moves != 1 {
		t.Error("drew", w, "with", top, "on top")
	}
	for range 8 { // the last one puts them back
		g.Turn()
	}
	if piles(g) != start {
		t.Error("the stock has another order now")
	}
	for g.Undo() {
		check(t, g)
	}
	if piles(g) != start || g.Moves != 0 {
		t.Error("undone wrong")
	}
	if g.piles[Stock].n, g.piles[Waste].n = 0, 0; g.Turn() {
		t.Error("turned nothing")
	}
}

// with makes a game out of what lies in some piles, for the rules only.
func with(lie map[Pile][]Card) *Game {
	g := &Game{Draw: 1}
	for p, cards := range lie {
		for _, c := range cards {
			g.piles[p].push(c)
		}
	}
	return g
}

const (
	spades = Card(iota * Ranks)
	hearts
	clubs
	diamonds
)

func TestCanMove(t *testing.T) {
	g := with(map[Pile][]Card{
		Waste:          {hearts + 3, hearts + 12},
		Foundation + 1: {hearts},
		Column:         {spades + 7, hearts + 6, clubs + 5},
		Column + 1:     {diamonds + 7},
		Column + 2:     {hearts + 1},
		Column + 3:     {clubs + 8},
		Column + 4:     {spades + 2},
	})
	for _, c := range []struct {
		from Pile
		n    int
		to   Pile
		ok   bool
	}{
		{Column, 1, Column + 1, false},     // 6 on 8
		{Column, 3, Column + 1, false},     // 8 on 8
		{Column, 2, Column + 3, false},     // 7 on 9
		{Column + 1, 1, Column + 3, true},  // red 8 on black 9
		{Column + 3, 1, Column + 1, false}, // the other way round
		{Column + 2, 1, Foundation + 1, true},
		{Column + 2, 1, Foundation, false},     // another suit
		{Column + 2, 1, Column + 4, true},      // red 2 on black 3
		{Column + 4, 1, Foundation, false},     // a 3 on nothing
		{Foundation + 1, 1, Column + 2, false}, // same colour
		{Waste, 1, Column + 5, true},           // a king
		{Waste, 2, Column + 5, false},
		{Column + 1, 1, Column + 5, false}, // not a king
		{Column + 1, 1, Column + 1, false},
		{Column + 1, 1, Waste, false},
		{Column + 5, 1, Column + 1, false}, // nothing there
		{Column, 4, Column + 1, false},
		{Column, 0, Column + 1, false},
		{Stock, 1, Column, false},
	} {
		if g.CanMove(c.from, c.n, c.to) != c.ok {
			t.Errorf("%+v", c)
		}
	}
	if to, ok := g.Best(Column+2, 1); !ok || to != Foundation+1 {
		t.Error("the foundation doesn't come first:", to)
	}
	if to, ok := g.Best(Waste, 1); !ok || to != Column+5 {
		t.Error("the king went to", to)
	}
	g.Move(Waste, 1, Column+5)
	if to, ok := g.Best(Column+5, 1); ok {
		t.Error("the king moved again, to", to)
	}
	g.piles[Column].down = 2
	if g.CanMove(Column, 2, Column+3) || g.CanTake(Column, 2) {
		t.Error("took a card that is face down")
	}
}

// play makes a legal move or takes one back, and returns false if it chose
// one that can't be made.
func play(g *Game, random *rand.Rand) bool {
	switch random.IntN(8) {
	case 0:
		return g.Turn()
	case 1:
		return g.Undo()
	}
	from := Pile(random.IntN(int(Piles)))
	n := random.IntN(4) + 1
	return g.Move(from, n, Pile(random.IntN(int(Piles))))
}

func TestRandomMoves(t *testing.T) {
	for seed := range uint64(60) {
		random := rand.New(rand.NewPCG(seed, 1))
		g := Deal(1+2*int(seed%2), seed)
		start := piles(g)
		done := 0
		for range 6000 {
			before := piles(g)
			if ok := play(g, random); ok {
				done++
			} else if piles(g) != before {
				t.Fatal("changed without a move")
			}
			check(t, g)
			if done%50 == 0 {
				b := g.Append(nil)
				r := Restore(b)
				if r == nil || !bytes.Equal(r.Append(nil), b) || len(b) > SaveMax {
					t.Fatal("not the same after a save of", len(b))
				}
			}
		}
		if done < 300 {
			t.Error("only", done, "moves")
		}
		short := g.Moves < UndoMax
		for g.Undo() {
			check(t, g)
		}
		if short && piles(g) != start {
			t.Error("undo doesn't lead back to the start")
		}
	}
}

func TestUndoLimit(t *testing.T) {
	g := Deal(1, 3)
	for range UndoMax + 70 {
		g.Turn()
	}
	b := g.Append(nil)
	if len(b) != SaveMax {
		t.Errorf("%d bytes, not %d", len(b), SaveMax)
	}
	for _, g := range []*Game{g, Restore(b)} {
		n := 0
		for g.Undo() {
			n++
		}
		if n != UndoMax || g.Moves != 70 {
			t.Error(n, "undone,", g.Moves, "left")
		}
		check(t, g)
	}
}

// solve plays by tapping whatever fits, until the game can finish.
func solve(g *Game) bool {
	for idle := 0; idle < 60 && !g.CanFinish(); idle++ {
		for p := Waste; p < Piles; p++ {
			if p >= Foundation && p < Column || len(g.Cards(p)) == 0 {
				continue
			}
			n := len(g.Cards(p)) - g.Down(p)
			if p == Waste {
				n = 1
			}
			to, ok := g.Best(p, 1)
			if !ok || to >= Column && p >= Column {
				to, ok = g.Best(p, n)
				if p >= Column && n == len(g.Cards(p)) {
					ok = false
				}
			} else {
				n = 1
			}
			if ok && g.Move(p, n, to) {
				idle = 0
			}
		}
		g.Turn()
	}
	return g.CanFinish()
}

func TestFinish(t *testing.T) {
	finished := [2]int{}
	for seed := range uint64(400) {
		g := Deal(1+2*int(seed%2), seed)
		if !solve(g) {
			continue
		}
		finished[seed%2]++
		for i := 0; !g.Won(); i++ {
			if !g.CanFinish() || !g.Finish() || i > 1000 {
				t.Fatal("got stuck with seed", seed)
			}
			check(t, g)
		}
		if g.CanFinish() {
			t.Error("finish what?")
		}
	}
	if finished[0] < 5 || finished[1] < 1 {
		t.Error("too few games finished:", finished)
	}
}

func TestDamaged(t *testing.T) {
	g := Deal(3, 9)
	random := rand.New(rand.NewPCG(9, 9))
	for range 3000 {
		play(g, random)
	}
	good := g.Append(nil)
	if Restore(nil) != nil || Restore(append(good[:len(good):len(good)], 0)) != nil {
		t.Error("took a wrong length")
	}
	for n := range good {
		if Restore(good[:n:n]) != nil {
			t.Fatal("took a part of", n, "bytes")
		}
	}
	twice := bytes.Clone(good)

	if twice[3] < 2 {
		t.Fatal("no cards in the stock to try with")
	}
	twice[5] = twice[6]
	if Restore(twice) != nil {
		t.Error("took a card that is there twice")
	}
	for range 200000 {
		b := bytes.Clone(good)
		for range random.IntN(4) + 1 {
			b[random.IntN(len(b))] = byte(random.Uint32())
		}
		if g := Restore(b); g != nil {
			check(t, g)
			for g.Undo() {
				check(t, g)
			}
		}
	}
	for range 20000 {
		b := make([]byte, random.IntN(200))
		for i := range b {
			b[i] = byte(random.Uint32())
		}
		if Restore(b) != nil {
			t.Fatal("took noise")
		}
	}
}
