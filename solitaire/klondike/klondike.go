// Package klondike has the rules of Klondike, the best known Solitaire,
// without a screen.
package klondike

import "math/rand/v2"

// Card is one of the 52: 13 spades, then hearts, clubs and diamonds.
type Card uint8

const (
	Deck  = 52
	Suits = 4
	Ranks = 13
)

// Rank is 1 for an ace and 13 for a king.
func (c Card) Rank() int { return int(c)%Ranks + 1 }

// Suit is 0 for spades, then hearts, clubs and diamonds.
func (c Card) Suit() int { return int(c) / Ranks }

func (c Card) Red() bool { return c.Suit()%2 == 1 }

// Pile is a place for cards.
type Pile uint8

const (
	Stock      Pile = iota // face down, to draw from
	Waste                  // drawn from the stock
	Foundation             // the first of 4, one for each suit in their order
	Column     = Foundation + Suits
	Columns    = 7
	Piles      = Column + Columns
)

// foundation is where a card has to go in the end.
func foundation(c Card) Pile { return Foundation + Pile(c.Suit()) }

const (
	// pileMax is how many cards a pile can have: 24 are left after dealing,
	// and a column has at most 6 face down and 13 face up.
	pileMax = 24
	// UndoMax is how many moves can be taken back.
	UndoMax = 500
)

type pile struct {
	cards   [pileMax]Card // the last one is on top
	n, down uint8         // the first down cards of a column are face down
}

// Game is one round.
type Game struct {
	Draw  int // cards at a time, 1 or 3
	Moves int

	piles [Piles]pile
	past  [UndoMax]move // a ring
	first int           // the oldest one in it
	count int
}

// move is a move in two bytes: from, to, how many cards, and whether that
// turned over the card below them.
type move uint16

func newMove(from, to Pile, n int, turned bool) move {
	m := move(from) | move(to)<<4 | move(n)<<8
	if turned {
		m |= 1 << 13
	}
	return m
}

func (m move) from() Pile   { return Pile(m & 15) }
func (m move) to() Pile     { return Pile(m >> 4 & 15) }
func (m move) n() int       { return int(m >> 8 & 31) }
func (m move) turned() bool { return m>>13 != 0 }

// Deal starts a game. The same seed deals the same cards.
func Deal(draw int, seed uint64) *Game {
	g := &Game{Draw: draw}
	at := 0
	order := rand.New(rand.NewPCG(seed, 0)).Perm(Deck)
	put := func(p Pile, n int) {
		for range n {
			g.piles[p].push(Card(order[at]))
			at++
		}
	}
	for i := range Pile(Columns) {
		put(Column+i, int(i)+1)
		g.piles[Column+i].down = uint8(i)
	}
	put(Stock, Deck-at)
	return g
}

func (p *pile) push(c Card) {
	p.cards[p.n] = c
	p.n++
}

func (p *pile) top() Card { return p.cards[p.n-1] }

// Cards are the cards of a pile, the top one last. Don't change them.
func (g *Game) Cards(p Pile) []Card { return g.piles[p].cards[:g.piles[p].n] }

// Down is how many cards of a pile are face down, from the first one on.
func (g *Game) Down(p Pile) int {
	if p == Stock {
		return int(g.piles[p].n)
	}
	return int(g.piles[p].down)
}

// CanTake reports whether the top n cards of a pile can be picked up together.
func (g *Game) CanTake(from Pile, n int) bool {
	if from >= Column {
		return n > 0 && n <= int(g.piles[from].n)-g.Down(from)
	}
	return from != Stock && n == 1 && g.piles[from].n > 0
}

// CanMove reports whether the top n cards of a pile may go to another one.
func (g *Game) CanMove(from Pile, n int, to Pile) bool {
	if !g.CanTake(from, n) || from == to || to < Foundation {
		return false
	}
	p, onto := &g.piles[from], &g.piles[to]
	c := p.cards[int(p.n)-n]
	switch {
	case to < Column:
		return n == 1 && to == foundation(c) && c.Rank() == int(onto.n)+1
	case onto.n == 0:
		return c.Rank() == Ranks
	}
	return fits(c, onto.top())
}

// fits reports whether c may lie on another card in a column.
func fits(c, on Card) bool { return c.Red() != on.Red() && c.Rank() == on.Rank()-1 }

// Move moves the top n cards of a pile, and turns over the one below them.
func (g *Game) Move(from Pile, n int, to Pile) bool {
	if !g.CanMove(from, n, to) {
		return false
	}
	g.carry(from, n, to)
	p := &g.piles[from]
	turned := p.n > 0 && p.down == p.n
	if turned {
		p.down--
	}
	g.remember(newMove(from, to, n, turned))
	return true
}

// Turn draws from the stock, or puts the waste back if that is empty.
func (g *Game) Turn() bool {
	from, to, n := Stock, Waste, min(g.Draw, int(g.piles[Stock].n))
	if n == 0 {
		from, to, n = Waste, Stock, int(g.piles[Waste].n)
	}
	if n == 0 {
		return false
	}
	g.carry(from, n, to)
	g.remember(newMove(from, to, n, false))
	return true
}

// carry takes the top n cards elsewhere. They change their order between
// stock and waste, because they are turned over one by one.
func (g *Game) carry(from Pile, n int, to Pile) {
	p, onto := &g.piles[from], &g.piles[to]
	for i := range n {
		at := int(p.n) - n + i
		if to < Foundation {
			at = int(p.n) - 1 - i
		}
		onto.push(p.cards[at])
	}
	p.n -= uint8(n)
}

func (g *Game) remember(m move) {
	g.Moves++
	if g.count == UndoMax {
		g.first = (g.first + 1) % UndoMax
		g.count--
	}
	g.past[(g.first+g.count)%UndoMax] = m
	g.count++
}

// CanUndo reports whether there is a move to take back.
func (g *Game) CanUndo() bool { return g.count > 0 }

// Undo takes back the last move.
func (g *Game) Undo() bool {
	if g.count == 0 {
		return false
	}
	g.count--
	g.Moves = max(g.Moves-1, 0)
	m := g.past[(g.first+g.count)%UndoMax]
	if m.turned() {
		g.piles[m.from()].down++
	}
	g.carry(m.to(), m.n(), m.from())
	return true
}

// Best finds a place for the top n cards of a pile: the foundation, or a
// column, or an empty one if that is of any use.
func (g *Game) Best(from Pile, n int) (to Pile, ok bool) {
	empty := Piles
	for to := Foundation; to < Piles; to++ {
		switch {
		case !g.CanMove(from, n, to):
		case to >= Column && g.piles[to].n == 0:
			empty = min(empty, to)
		default:
			return to, true
		}
	}
	if from >= Column && int(g.piles[from].n) == n {
		empty = Piles // it would leave one empty column for another
	}
	return empty, empty < Piles
}

// Won reports whether all cards are on the foundations.
func (g *Game) Won() bool {
	n := 0
	for i := range Pile(Suits) {
		n += int(g.piles[Foundation+i].n)
	}
	return n == Deck
}

// CanFinish reports whether Finish leads to the end: no card of a column is
// face down, and every other one can be reached.
func (g *Game) CanFinish() bool {
	for i := range Pile(Columns) {
		if g.piles[Column+i].down > 0 {
			return false
		}
	}
	return !g.Won() && (g.Draw == 1 || g.piles[Stock].n+g.piles[Waste].n == 0)
}

// Finish makes the next move towards the end of a game for which CanFinish is
// true.
func (g *Game) Finish() bool {
	for from := Waste; from < Piles; from++ {
		if from >= Foundation && from < Column || g.piles[from].n == 0 {
			continue
		}
		if g.Move(from, 1, foundation(g.piles[from].top())) {
			return true
		}
	}
	return g.Turn()
}
