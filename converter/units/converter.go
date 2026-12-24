package units

import (
	"strconv"
	"strings"

	"tinyutils/calculator/calc"
)

// Converter is what someone chose and typed. Give it keys with Press, and
// show Input and Result.
type Converter struct {
	Category int // change it with SetCategory
	pairs    [len(Categories)]pair
	typed    string // digits and at most one point
	negative bool   // only counts in a category with negative values
	fresh    bool   // the next digit starts a new number
}

// pair is the units above and below.
type pair [2]int

// Key is a key of the number pad: a digit or one of these.
type Key rune

const (
	Point     Key = '.'
	Sign      Key = '±'
	Clear     Key = 'C'
	Backspace Key = '\b'
)

const maxDigits = 12

// New starts with an inch.
func New() *Converter {
	c := &Converter{typed: "1", fresh: true}
	for i := range Categories {
		k := &Categories[i]
		c.pairs[i] = pair{k.find(k.from), k.find(k.to)}
	}
	return c
}

// Kind is the category.
func (c *Converter) Kind() *Category { return &Categories[c.Category] }

// SetCategory goes to other units. Each category remembers its own.
func (c *Converter) SetCategory(i int) {
	if i != c.Category {
		c.Category, c.fresh = i, true
	}
}

// Chosen is the number of the upper unit, for side 0, or of the lower one.
func (c *Converter) Chosen(side int) int { return c.pairs[c.Category][side] }

// Unit is the upper or the lower unit.
func (c *Converter) Unit(side int) *Unit { return &c.Kind().Units[c.Chosen(side)] }

// Choose picks a unit. If the other side has it, that gets this side's.
func (c *Converter) Choose(side, unit int) {
	p := &c.pairs[c.Category]
	if p[1-side] == unit {
		p[1-side] = p[side]
	}
	p[side] = unit
}

// Swap changes the units over. The number stays.
func (c *Converter) Swap() {
	p := &c.pairs[c.Category]
	p[0], p[1] = p[1], p[0]
}

// Press does what a key says. It returns false if that changes nothing.
func (c *Converter) Press(k Key) bool {
	typed, negative := c.typed, c.negative
	switch {
	case k == Sign:
		if c.Kind().Negative {
			c.negative = !c.negative
		}
	case k == Clear:
		c.typed, c.negative = "0", false
	case k == Backspace:
		if c.typed = c.typed[:len(c.typed)-1]; c.typed == "" {
			c.typed, c.negative = "0", false
		}
	case k == Point || k >= '0' && k <= '9':
		if c.fresh {
			c.typed, c.negative = "0", false
		}
		c.typed = add(c.typed, k)
	}
	c.fresh = false
	return typed != c.typed || negative != c.negative
}

// add types a digit or a point after s, if that is possible.
func add(s string, k Key) string {
	point := strings.Contains(s, ".")
	switch {
	case k == Point:
		if point {
			return s
		}
	case s == "0":
		s = ""
	case len(strings.Replace(s, ".", "", 1)) >= maxDigits:
		return s
	}
	return s + string(rune(k))
}

func (c *Converter) isNegative() bool { return c.negative && c.Kind().Negative }

// Input is what was typed, with commas between thousands.
func (c *Converter) Input() string {
	var b []byte
	if c.isNegative() {
		b = append(b, "–"...)
	}
	whole := strings.IndexByte(c.typed, '.')
	if whole < 0 {
		whole = len(c.typed)
	}
	for i := range whole {
		if i > 0 && (whole-i)%3 == 0 {
			b = append(b, ',')
		}
		b = append(b, c.typed[i])
	}
	return string(append(b, c.typed[whole:]...))
}

// Result is the number in the lower unit. ok is false if it is a message
// instead.
func (c *Converter) Result() (s string, ok bool) {
	v, _ := strconv.ParseFloat(c.typed, 64)
	if c.isNegative() {
		v = -v
	}
	if v, ok = c.Kind().convert(v, c.Chosen(0), c.Chosen(1)); !ok {
		return "Below absolute zero", false
	}
	return format(v), true
}

// format writes a number like the calculator, but with 8 digits, which hides
// what a float64 can't hold. Below 1e12, no digit before the point is rounded
// away: a GiB has 1,073,741,824 bytes.
func format(v float64) string {
	if v == 0 {
		return "0"
	}
	sign := ""
	if v < 0 {
		sign, v = "–", -v
	}
	digits := 8
	for top := 1e8; v >= top && v < 1e12; top *= 10 {
		digits++
	}
	// That gives 2.54 as 2.5400000e+00.
	var room [32]byte
	b := strconv.AppendFloat(room[:0], v, 'e', digits-1, 64)
	coef, i := uint64(0), 0
	for ; b[i] != 'e'; i++ {
		if b[i] != '.' {
			coef = coef*10 + uint64(b[i]-'0')
		}
	}
	exp, _ := strconv.Atoi(string(b[i+1:]))
	return sign + calc.New(coef, exp-digits+1).String()
}
