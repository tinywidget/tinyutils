package calc

import (
	"math/big"
	"math/rand"
	"strings"
	"testing"
)

// press presses a key for each character. ÷ × – stand for the keys that show
// them.
func press(c *Calculator, keys string) {
	for _, r := range keys {
		switch r {
		case ' ':
			continue
		case '×':
			r = rune(Times)
		case '÷':
			r = rune(Divide)
		case '–':
			r = rune(Minus)
		}
		c.Press(Key(r))
	}
}

func TestKeys(t *testing.T) {
	for _, test := range []struct{ keys, expression, display string }{
		// Typing.
		{"", "", "0"},
		{"007", "", "7"},
		{"1234567", "", "1,234,567"},
		{"1234.5678", "", "1,234.5678"},
		{".5", "", "0.5"},
		{"5.", "", "5."},
		{"1.2.3", "", "1.23"},
		{"1.50", "", "1.50"},
		{"0.00", "", "0.00"},
		{"1234567890123456", "", "123,456,789,012"},
		{"0.12345678901234", "", "0.123456789012"},
		{"5n", "", "–5"},
		{"5nn", "", "5"},
		{"n5", "", "–5"},

		// Simple steps.
		{"12+30=", "12 + 30 =", "42"},
		{"0.1+0.2=", "0.1 + 0.2 =", "0.3"},
		{"5–8=", "5 – 8 =", "–3"},
		{"1.1×1.1=", "1.1 × 1.1 =", "1.21"},
		{"1÷3=", "1 ÷ 3 =", "0.333333333333"},
		{"2÷3=", "2 ÷ 3 =", "0.666666666667"},
		{"1÷3×3=", "1 ÷ 3 × 3 =", "1"},
		{"1÷3×3–1=", "1 ÷ 3 × 3 – 1 =", "0"},
		{"1–0.999999999999=", "1 – 0.999999999999 =", "1e–12"},
		{"5×3n=", "5 × –3 =", "–15"},
		{"0×5n=", "0 × –5 =", "0"},
		{"+5=", "0 + 5 =", "5"},
		{"5=", "", "5"},

		// Chains, with × and ÷ first.
		{"2+3×4=", "2 + 3 × 4 =", "14"},
		{"2×3+4=", "2 × 3 + 4 =", "10"},
		{"10–4–3=", "10 – 4 – 3 =", "3"},
		{"100÷10÷5=", "100 ÷ 10 ÷ 5 =", "2"},
		{"2+3+", "2 + 3 + ", "5"},
		{"2+3×", "2 + 3 × ", "3"},
		{"2+3×4×", "2 + 3 × 4 × ", "12"},
		{"2+3×4+", "2 + 3 × 4 + ", "14"},
		{"5+×–2=", "5 – 2 =", "3"},
		{"5+=", "", "5"},
		{"2+3+=", "2 + 3 =", "5"},

		// After "=".
		{"2+3==", "5 + 3 =", "8"},
		{"2+3===", "8 + 3 =", "11"},
		{"2+3×4==", "14 × 4 =", "56"},
		{"2+3=7", "", "7"},
		{"2+3=.", "", "0."},
		{"2+3=×4=", "5 × 4 =", "20"},
		{"2+3=n", "", "–5"},
		{"2+3=n+1=", "–5 + 1 =", "–4"},
		{"2+3=%", "", "5%"},
		{"2+3=c", "", "0"},

		// Percent.
		{"200+10%=", "200 + 10% =", "220"},
		{"200–10%=", "200 – 10% =", "180"},
		{"200×10%=", "200 × 10% =", "20"},
		{"200÷10%=", "200 ÷ 10% =", "2,000"},
		{"100+50–10%=", "100 + 50 – 10% =", "135"},
		{"200+10%×3=", "200 + 10% × 3 =", "200.3"},
		{"50%=", "50% =", "0.5"},
		{"50%%=", "50% =", "0.5"},
		{"200+10%==", "220 + 10% =", "242"},
		{"5+%", "5 + ", "5"},
		{"10%5", "", "5"},

		// Backspace.
		{"123b", "", "12"},
		{"1.5bb", "", "1"},
		{"0.05bb", "", "0."},
		{"5b", "", "0"},
		{"bb", "", "0"},
		{"12+b", "", "12"},
		{"12+b3", "", "123"},
		{"12+5bb", "", "12"},
		{"5%b", "", "5"},
		{"2+3=b", "2 + ", "3"},
		{"2+3=b4=", "2 + 34 =", "36"},

		// Errors.
		{"5÷0=", "5 ÷ 0", "Can't divide by zero"},
		{"5÷0+", "5 ÷ 0", "Can't divide by zero"},
		{"0÷0=", "0 ÷ 0", "Can't divide by zero"},
		{"5÷0=+=n%", "5 ÷ 0", "Can't divide by zero"},
		{"5÷0=b", "5 ÷ ", "0"},
		{"5÷0=b2=", "5 ÷ 2 =", "2.5"},
		{"5÷0=7", "", "7"},
		{"5÷0=c", "", "0"},

		// Big and small.
		{"999999999999+1=", "999,999,999,999 + 1 =", "1e12"},
		{"999999999999×999999999999=", "999,999,999,999 × 999,999,999,999 =", "9.99999999998e23"},
		{"1÷80000=", "1 ÷ 80,000 =", "0.0000125"},
		{"1÷30000=", "1 ÷ 30,000 =", "3.33333333333e–5"},
	} {
		var c Calculator
		press(&c, test.keys)
		if e, d := c.Expression(), c.Display(); e != test.expression || d != test.display {
			t.Errorf("%s: %q, %q; want %q, %q", test.keys, e, d, test.expression, test.display)
		}
	}
}

func TestLimits(t *testing.T) {
	var c Calculator
	press(&c, "10×10=")
	for range 97 {
		press(&c, "=")
	}
	if d := c.Display(); d != "1e99" {
		t.Error(d)
	}
	press(&c, "=")
	if c.Err() != ErrOverflow {
		t.Error(c.Err(), c.Display())
	}

	c = Calculator{}
	press(&c, "1÷10=")
	for range 98 {
		press(&c, "=")
	}
	if d := c.Display(); d != "1e–99" {
		t.Error(d)
	}
	press(&c, "=")
	if d := c.Display(); d != "0" {
		t.Error(d)
	}

	c = Calculator{}
	for range maxTerms {
		press(&c, "1+")
	}
	if c.Err() != ErrTooLong {
		t.Error(c.Err())
	}
	if e := c.Expression(); !strings.HasPrefix(e, "… + 1") {
		t.Error(e)
	}
	press(&c, "b=")
	if d := c.Display(); d != "100" {
		t.Error(d)
	}
}

// rat is n without rounding.
func rat(n Number) *big.Rat {
	r := new(big.Rat).SetInt(new(big.Int).SetUint64(n.coef))
	p := new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(max(n.exp, -n.exp))), nil))
	if n.exp < 0 {
		r.Quo(r, p)
	} else {
		r.Mul(r, p)
	}
	if n.neg {
		r.Neg(r)
	}
	return r
}

// TestAgainstExact compares with fractions of any size.
func TestAgainstExact(t *testing.T) {
	rnd := rand.New(rand.NewSource(1))
	number := func() Number {
		n := New(rnd.Uint64()>>rnd.Intn(64), rnd.Intn(25)-12)
		if rnd.Intn(2) == 0 {
			n = n.negate()
		}
		return n
	}
	half := big.NewRat(1, 1)
	half.Quo(half, new(big.Rat).SetInt64(2*1e17)) // half of the last of 18 digits
	for range 300000 {
		a, b := number(), number()
		x, y, want := rat(a), rat(b), new(big.Rat)
		op := []Key{Plus, Minus, Times, Divide}[rnd.Intn(4)]
		switch op {
		case Plus:
			want.Add(x, y)
		case Minus:
			want.Sub(x, y)
		case Times:
			want.Mul(x, y)
		case Divide:
			if b.coef == 0 {
				continue
			}
			want.Quo(x, y)
		}
		got, err := apply(op, a, b)
		if err != nil {
			t.Fatal(err)
		}
		if got.coef != 0 && (got.coef < pow10[17] || got.coef >= pow10[18]) {
			t.Fatalf("%v has %d", got, got.coef)
		}
		off := new(big.Rat).Sub(rat(got), want)
		limit := new(big.Rat).Mul(want, half)
		if op == Divide {
			limit.Mul(limit, big.NewRat(11, 10)) // it rounds twice
		}
		if got.coef == 0 && (op == Plus || op == Minus) {
			limit = new(big.Rat).Mul(x, big.NewRat(1, 1e15)) // cancelled
		}
		if off.Abs(off).Cmp(limit.Abs(limit)) > 0 {
			t.Fatalf("%v %c %v = %v, want %s", a, op, b, got, want.FloatString(30))
		}
	}
}

func TestString(t *testing.T) {
	for _, test := range []struct {
		n    Number
		want string
	}{
		{Number{}, "0"},
		{New(1, 0), "1"},
		{New(1, 11), "100,000,000,000"},
		{New(1, 12), "1e12"},
		{New(999999999999999, -3), "1e12"},
		{New(9999999999994, -1), "999,999,999,999"},
		{New(1, -9), "0.000000001"},
		{New(1, -10), "1e–10"},
		{New(15, 17).negate(), "–1.5e18"},
		{New(123456789012345678, -20), "0.00123456789012"},
	} {
		if got := test.n.String(); got != test.want {
			t.Errorf("%d e%d: %s, want %s", test.n.coef, test.n.exp, got, test.want)
		}
	}
}

// TestAnyKeys presses keys at random. Nothing may crash or get too long for
// the display.
func TestAnyKeys(t *testing.T) {
	rnd := rand.New(rand.NewSource(2))
	var c Calculator
	const keys = "0123456789.+-*/=%ncb0099**="
	for range 500000 {
		c.Press(Key(keys[rnd.Intn(len(keys))]))
		c.Expression()
		if d := c.Display(); c.Err() == nil && len([]rune(d)) > 20 {
			t.Fatal(d, c.Expression())
		}
	}
}
