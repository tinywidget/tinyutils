// Package solver finds out how many solutions a Sudoku has and how hard it is.
// It is for making and testing puzzles on a PC; the app doesn't use it.
package solver

import "math/bits"

// Grid has the digits of the 81 cells, row after row, and 0 for empty ones.
type Grid [81]uint8

// Parse reads a grid from 81 characters, with '.' for empty cells.
func Parse(s string) (g Grid) {
	for i := range g {
		if s[i] != '.' {
			g[i] = s[i] - '0'
		}
	}
	return
}

const all = 1<<9 - 1 // a bit for each digit

// units are the 27 rows, columns and boxes. The boxes come last.
var units = func() (u [27][9]int) {
	for i := range 9 {
		for j := range 9 {
			u[i][j] = 9*i + j
			u[9+i][j] = 9*j + i
			u[18+i][j] = 27*(i/3) + 3*(i%3) + 9*(j/3) + j%3
		}
	}
	return
}()

func box(i int) int { return i/27*3 + i%9/3 }

// Solutions counts the solutions of g, up to limit. order says which digits to
// try first, and last becomes the last solution found; both may be nil.
func Solutions(g Grid, limit int, order []int, last *Grid) int {
	var used [27]uint16
	for i, d := range g {
		if d == 0 {
			continue
		}
		bit := uint16(1) << (d - 1)
		for _, u := range [3]int{i / 9, 9 + i%9, 18 + box(i)} {
			if used[u]&bit != 0 {
				return 0
			}
			used[u] |= bit
		}
	}
	return count(&g, &used, limit, order, last)
}

func count(g *Grid, used *[27]uint16, limit int, order []int, last *Grid) int {
	// The empty cell with the fewest digits to try.
	at, free, least := -1, uint16(0), 10
	for i, d := range g {
		if d == 0 {
			f := all &^ (used[i/9] | used[9+i%9] | used[18+box(i)])
			if n := bits.OnesCount16(f); n < least {
				at, free, least = i, f, n
			}
		}
	}
	if at < 0 {
		if last != nil {
			*last = *g
		}
		return 1
	}
	n := 0
	for k := range 9 {
		d := k
		if order != nil {
			d = order[k]
		}
		bit := uint16(1) << d
		if free&bit == 0 || n >= limit {
			continue
		}
		g[at] = uint8(d + 1)
		used[at/9] ^= bit
		used[9+at%9] ^= bit
		used[18+box(at)] ^= bit
		n += count(g, used, limit-n, order, last)
		used[at/9] ^= bit
		used[9+at%9] ^= bit
		used[18+box(at)] ^= bit
	}
	g[at] = 0
	return n
}

// Grade solves g the way people do. It returns the hardest step needed:
//
//  1. the only place for a digit in a box
//  2. the only place in a row or column, or the only digit for a cell
//  3. pairs, and digits that a box allows in one row or column only
//
// or 0 if that isn't enough, so that one would have to guess.
func Grade(g Grid) int {
	var may [81]uint16
	for i := range may {
		may[i] = all
	}
	set := func(i int, d uint8) {
		g[i], may[i] = d, 0
		for _, u := range [3]int{i / 9, 9 + i%9, 18 + box(i)} {
			for _, c := range units[u] {
				may[c] &^= 1 << (d - 1)
			}
		}
	}
	left := 81
	for i, d := range g {
		if d > 0 {
			set(i, d)
			left--
		}
	}
	// only finds the one place for a digit in some units.
	only := func(units [][9]int) bool {
		for _, u := range units {
			for d := range 9 {
				n, at := 0, 0
				for _, c := range u {
					if may[c]>>d&1 != 0 {
						n, at = n+1, c
					}
				}
				if n == 1 {
					set(at, uint8(d+1))
					return true
				}
			}
		}
		return false
	}
	single := func() bool {
		for i, m := range may {
			if bits.OnesCount16(m) == 1 {
				set(i, uint8(bits.TrailingZeros16(m)+1))
				return true
			}
		}
		return false
	}
	hardest := 1
	for left > 0 {
		switch {
		case only(units[18:]):
			left--
		case only(units[:18]) || single():
			left--
			hardest = max(hardest, 2)
		case locked(&may) || pairs(&may):
			hardest = 3
		default:
			return 0
		}
	}
	return hardest
}

// locked looks for a digit whose places in one unit are all in another one
// too. It can't be anywhere else in that.
func locked(may *[81]uint16) bool {
	for a, u := range units {
		for b, v := range units {
			if a == b {
				continue
			}
			var inside, outside, rest uint16 // digits in both, only in u, only in v
			for _, c := range u {
				if in(b, c) {
					inside |= may[c]
				} else {
					outside |= may[c]
				}
			}
			for _, c := range v {
				if !in(a, c) {
					rest |= may[c]
				}
			}
			if gone := inside &^ outside & rest; gone != 0 {
				for _, c := range v {
					if !in(a, c) {
						may[c] &^= gone
					}
				}
				return true
			}
		}
	}
	return false
}

// in reports whether cell c is in a unit.
func in(unit, c int) bool {
	switch unit / 9 {
	case 0:
		return c/9 == unit
	case 1:
		return c%9 == unit-9
	}
	return box(c) == unit-18
}

// pairs looks for two cells of a unit that have only the same two digits, or
// that are the only places for two digits.
func pairs(may *[81]uint16) bool {
	for _, u := range units {
		for i, a := range u {
			for _, b := range u[i+1:] {
				var others uint16
				for _, c := range u {
					if c != a && c != b {
						others |= may[c]
					}
				}
				if may[a] == 0 || may[b] == 0 {
					continue
				}
				both := may[a] | may[b]
				if bits.OnesCount16(both) == 2 && others&both != 0 {
					for _, c := range u {
						if c != a && c != b {
							may[c] &^= both
						}
					}
					return true
				}
				hidden := may[a] & may[b] &^ others
				if bits.OnesCount16(hidden) == 2 && both != hidden {
					may[a], may[b] = hidden, hidden
					return true
				}
			}
		}
	}
	return false
}
