package mines

// SaveMax is the most that Append adds for a game of n cells.
func SaveMax(n int) int { return 2 + n }

// Append adds a game to to, for Restore.
func (g *Game) Append(to []byte) []byte {
	to = append(to, byte(g.Columns), byte(g.Rows))
	for i := range g.Cells {
		c, b := &g.Cells[i], byte(0)
		if c.Mine {
			b |= 1
		}
		if c.Open {
			b |= 2
		}
		if c.Flag {
			b |= 4
		}
		to = append(to, b)
	}
	return to
}

// Restore returns the game that Append wrote, or nil if that isn't a game that
// can go on. mines is for one that has no mines laid yet.
func Restore(b []byte, mines int) *Game {
	if len(b) < 2 || b[0] < 4 || b[1] < 4 || len(b) != 2+int(b[0])*int(b[1]) {
		return nil
	}
	columns, laid := int(b[0]), 0
	b, rows := b[2:], int(b[1])
	for _, c := range b {
		if c > 7 || c&2 != 0 && c&^2 != 0 { // an open mine or flag
			return nil
		}
		laid += int(c & 1)
	}
	if laid > len(b)-9 {
		return nil
	}
	if laid > 0 {
		mines = laid
	}
	g := New(columns, rows, mines)
	opened := false
	for i, c := range b {
		to := &g.Cells[i]
		to.Mine, to.Open, to.Flag = c&1 != 0, c&2 != 0, c&4 != 0
		if to.Flag {
			g.flags++
		}
		if to.Open {
			g.closed--
			opened = true
		}
		if to.Mine {
			cells, n := g.around(i)
			for _, o := range cells[:n] {
				g.Cells[o].Near++
			}
		}
	}
	// Mines are laid by the first dig, so there is either both or none.
	if opened != (laid > 0) || g.closed == 0 {
		return nil
	}
	if opened {
		g.State = Playing
	}
	return g
}
