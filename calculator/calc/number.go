// Package calc is a calculator without a screen. Give it keys with Press, and
// show what Display and Expression return.
package calc

import (
	"errors"
	"math/bits"
)

var (
	ErrDivideByZero = errors.New("Can't divide by zero")
	ErrOverflow     = errors.New("Number too big")
	ErrTooLong      = errors.New("Calculation too long")
)

// Number is a decimal number with 18 digits: coef times ten to the power of
// exp. Unlike a float64 it holds 0.1 exactly, and it needs only 64-bit whole
// numbers, which a small chip is good at.
type Number struct {
	coef uint64 // 0, or exactly 18 digits
	exp  int
	neg  bool
}

const (
	digits = 18
	maxTop = 99 // numbers reach up to 9.99...e99, and down to 1e-99
	// noise is how many leading digits a subtraction may cancel. If more are
	// gone, what is left comes from rounding, as in 1 ÷ 3 × 3 - 1.
	noise = 16
)

var pow10 = func() (p [20]uint64) {
	p[0] = 1
	for i := 1; i < len(p); i++ {
		p[i] = p[i-1] * 10
	}
	return
}()

// New returns coef times ten to the power of exp.
func New(coef uint64, exp int) Number { return round(false, 0, coef, exp) }

// round makes a Number from 128 bits, rounding to 18 digits.
func round(neg bool, hi, lo uint64, exp int) Number {
	if hi == 0 && lo == 0 {
		return Number{}
	}
	var last uint64 // the digit that was cut off last
	for hi > 0 || lo >= pow10[digits] {
		var rest uint64
		hi, rest = hi/10, hi%10
		lo, last = bits.Div64(rest, lo, 10)
		exp++
	}
	if last >= 5 {
		lo++
		if lo == pow10[digits] {
			lo /= 10
			exp++
		}
	}
	for lo < pow10[digits-1] {
		lo *= 10
		exp--
	}
	return Number{lo, exp, neg}
}

// top is the power of ten of the first digit.
func (n Number) top() int { return n.exp + digits - 1 }

func (n Number) negate() Number {
	n.neg = !n.neg && n.coef != 0
	return n
}

func (n Number) percent() Number {
	if n.coef != 0 {
		n.exp -= 2
	}
	return n
}

func add(a, b Number) Number {
	switch {
	case a.coef == 0:
		return b
	case b.coef == 0:
		return a
	case a.exp < b.exp:
		a, b = b, a
	}
	shift := a.exp - b.exp
	if shift > digits {
		return a // b is less than its last digit
	}
	hi, lo := bits.Mul64(a.coef, pow10[shift])
	if a.neg == b.neg {
		lo, carry := bits.Add64(lo, b.coef, 0)
		return round(a.neg, hi+carry, lo, b.exp)
	}
	neg := a.neg
	if hi == 0 && lo < b.coef {
		lo, neg = b.coef-lo, b.neg
	} else {
		var borrow uint64
		lo, borrow = bits.Sub64(lo, b.coef, 0)
		hi -= borrow
	}
	sum := round(neg, hi, lo, b.exp)
	if sum.top() <= a.top()-noise {
		return Number{}
	}
	return sum
}

func mul(a, b Number) Number {
	hi, lo := bits.Mul64(a.coef, b.coef)
	return round(a.neg != b.neg, hi, lo, a.exp+b.exp)
}

// div needs a b that isn't 0.
func div(a, b Number) Number {
	hi, lo := bits.Mul64(a.coef, pow10[digits])
	q, rest := bits.Div64(hi, lo, b.coef)
	if rest >= b.coef-rest {
		q++
	}
	return round(a.neg != b.neg, 0, q, a.exp-b.exp-digits)
}

// apply calculates a op b.
func apply(op Key, a, b Number) (Number, error) {
	var n Number
	switch op {
	case Plus:
		n = add(a, b)
	case Minus:
		n = add(a, b.negate())
	case Times:
		n = mul(a, b)
	case Divide:
		if b.coef == 0 {
			return n, ErrDivideByZero
		}
		n = div(a, b)
	}
	switch {
	case n.coef == 0 || n.top() < -maxTop:
		return Number{}, nil
	case n.top() > maxTop:
		return n, ErrOverflow
	}
	return n, nil
}
