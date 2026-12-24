package klondike

import "encoding/binary"

// SaveMax is the most bytes that Append adds.
const SaveMax = 1 + 2 + 2*int(Piles) + Deck + 2 + 2*UndoMax

// Append adds the whole game to to, with the moves that can be taken back.
func (g *Game) Append(to []byte) []byte {
	to = append(to, byte(g.Draw))
	to = binary.LittleEndian.AppendUint16(to, uint16(min(g.Moves, 0xFFFF)))
	for i := range len(g.piles) {
		p := &g.piles[i]
		to = append(to, p.n, p.down)
		for _, c := range p.cards[:p.n] {
			to = append(to, byte(c))
		}
	}
	to = binary.LittleEndian.AppendUint16(to, uint16(g.count))
	for i := range g.count {
		to = binary.LittleEndian.AppendUint16(to, uint16(g.past[(g.first+i)%UndoMax]))
	}
	return to
}

// Restore is the opposite of Append. It returns nil if from isn't exactly a
// game that can happen.
func Restore(from []byte) *Game {
	next := func(n int) []byte {
		if len(from) < n {
			from = nil
			return nil
		}
		b := from[:n]
		from = from[n:]
		return b
	}
	b := next(3)
	if b == nil || b[0] != 1 && b[0] != 3 {
		return nil
	}
	g := &Game{Draw: int(b[0]), Moves: int(binary.LittleEndian.Uint16(b[1:]))}
	var seen uint64
	for i := range len(g.piles) {
		p := &g.piles[i]
		b := next(2)
		if b == nil || b[0] > pileMax {
			return nil
		}
		p.n, p.down = b[0], b[1]
		cards := next(int(p.n))
		if cards == nil {
			return nil
		}
		for j, c := range cards {
			if c >= Deck {
				return nil
			}
			p.cards[j] = Card(c)
			seen |= 1 << c
		}
	}
	b = next(2)
	if b == nil || seen != 1<<Deck-1 || !g.valid() {
		return nil
	}
	g.count = int(binary.LittleEndian.Uint16(b))
	if g.count > UndoMax || len(from) != 2*g.count {
		return nil
	}
	for i := range g.count {
		g.past[i] = move(binary.LittleEndian.Uint16(next(2)))
	}
	if !g.undoable() {
		return nil
	}
	return g
}

// valid reports whether the cards lie as the rules allow. It counts them, but
// doesn't look for one that is there twice.
func (g *Game) valid() bool {
	total := 0
	for i := range len(g.piles) {
		at, p := Pile(i), &g.piles[i]
		total += int(p.n)
		if at < Column && p.down != 0 || p.down > p.n || p.down == p.n && p.n > 0 {
			return false
		}
		for j, c := range p.cards[:p.n] {
			switch {
			case at < Foundation:
			case at < Column:
				if foundation(c) != at || c.Rank() != j+1 {
					return false
				}
			case j > int(p.down) && !fits(c, p.cards[j-1]):
				return false
			}
		}
	}
	return total == Deck && g.piles[Stock].n+g.piles[Waste].n <= pileMax
}

// undoable takes back all moves of a copy to see if that works.
func (g *Game) undoable() bool {
	was := new(Game)
	*was = *g
	for was.count > 0 {
		m := was.past[(was.first+was.count-1)%UndoMax]
		from, to, n := m.from(), m.to(), m.n()
		if m>>14 != 0 || from >= Piles || to >= Piles || from == to || n == 0 ||
			n > int(was.piles[to].n) || n+int(was.piles[from].n) > pileMax {
			return false
		}
		// Only the stock and the waste may exchange cards.
		if (from == Stock) != (to == Waste) || (to == Stock) != (from == Waste && to < Foundation) ||
			m.turned() && from < Column {
			return false
		}
		// Only between columns several cards move together.
		if n > 1 && to >= Foundation && (from < Column || to < Column) {
			return false
		}
		if was.Undo(); !was.valid() {
			return false
		}
	}
	return true
}
