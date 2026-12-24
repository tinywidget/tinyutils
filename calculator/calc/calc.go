package calc

// Key is a key of the calculator. The digits are '0' to '9'.
type Key byte

const (
	Point     Key = '.'
	Plus      Key = '+'
	Minus     Key = '-'
	Times     Key = '*'
	Divide    Key = '/'
	Equals    Key = '='
	Percent   Key = '%'
	Sign      Key = 'n' // changes between plus and minus
	Clear     Key = 'c'
	Backspace Key = 'b'
)

const (
	maxTerms = 100
	maxTyped = 12 // digits one can type in a number
	maxShown = 12 // terms in Expression
)

// Calculator is ready to use as it is.
//
// It keeps the calculation as terms: "2 + 3 × 4" is 2, "+ 3" and "× 4". The
// last one is what is being typed. Nothing is calculated before it has to be
// shown, so Backspace can go back over everything, "=" included.
type Calculator struct {
	terms  []term
	done   bool // "=" was pressed, and result is the answer
	result Number
	err    error
	text   []byte // memory for Expression
}

type term struct {
	op      Key // what stands before it
	kind    kind
	percent bool

	number Number // if it is a result

	// If it was typed. This keeps the zeros in "1.50".
	typed    uint64
	decimals int // -1 without a point
	neg      bool
}

type kind uint8

const (
	blank kind = iota // nothing typed yet
	typed
	result
)

func (t *term) value() Number {
	n := t.number
	if t.kind == typed {
		n = New(t.typed, -max(t.decimals, 0))
		if t.neg {
			n = n.negate()
		}
	}
	if t.percent {
		n = n.percent()
	}
	return n
}

func (t *term) append(to []byte) []byte {
	if t.kind == typed {
		if t.neg {
			to = append(to, "–"...)
		}
		to = appendPlain(to, t.typed, max(t.decimals, 0))
		if t.decimals == 0 {
			to = append(to, '.')
		}
	} else {
		to = t.number.append(to)
	}
	if t.percent {
		to = append(to, '%')
	}
	return to
}

// begin starts a typed number in place of what is there.
func (t *term) begin() { *t = term{op: t.op, kind: typed, decimals: -1} }

func isDigit(k Key) bool { return k >= '0' && k <= '9' }

func (c *Calculator) last() *term {
	if len(c.terms) == 0 {
		c.terms = append(c.terms, term{})
	}
	return &c.terms[len(c.terms)-1]
}

func (c *Calculator) clear() {
	c.terms, c.done, c.err = c.terms[:0], false, nil
}

// Press does what a key says.
func (c *Calculator) Press(k Key) {
	fresh := isDigit(k) || k == Point // starts a new calculation after "="
	switch {
	case k == Clear:
		c.clear()
		return
	case k == Backspace && (c.done || c.err != nil):
		c.done, c.err = false, nil // back to the calculation, to change it
		return
	case c.err != nil && !fresh:
		return
	case c.done && k == Equals:
		c.repeat()
		return
	case c.err != nil || c.done && fresh:
		c.clear()
	case c.done:
		c.clear()
		c.terms = append(c.terms, term{kind: result, number: c.result})
	}

	t := c.last()
	switch k {
	case Plus, Minus, Times, Divide:
		c.operator(k)
	case Equals:
		c.equals()
	case Backspace:
		c.backspace()
	case Percent:
		t.percent = t.kind != blank
	case Sign:
		switch t.kind {
		case blank:
			t.begin()
			t.neg = true
		case typed:
			t.neg = !t.neg
		case result:
			t.number = t.number.negate()
		}
	case Point:
		if t.kind != typed || t.percent {
			t.begin()
		}
		t.decimals = max(t.decimals, 0)
	default:
		if !isDigit(k) {
			return
		}
		if t.kind != typed || t.percent {
			t.begin()
		}
		if t.typed >= pow10[maxTyped-1] || t.decimals >= maxTyped {
			return
		}
		t.typed = t.typed*10 + uint64(k-'0')
		if t.decimals >= 0 {
			t.decimals++
		}
	}
}

func (c *Calculator) operator(k Key) {
	t := c.last()
	if t.kind == blank {
		if len(c.terms) > 1 {
			t.op = k // changed their mind
			return
		}
		t.begin() // a 0
	}
	if _, _, c.err = calculate(c.terms); c.err != nil {
		return
	}
	if len(c.terms) == maxTerms {
		c.err = ErrTooLong
		return
	}
	c.terms = append(c.terms, term{op: k})
}

func (c *Calculator) equals() {
	if c.last().kind == blank && len(c.terms) > 1 {
		c.terms = c.terms[:len(c.terms)-1] // "5 + =" is 5
	}
	if len(c.terms) == 1 && !c.last().percent {
		return
	}
	c.result, _, c.err = calculate(c.terms)
	c.done = c.err == nil
}

// repeat does the last step again with the result: 2 + 3 = = is 8.
func (c *Calculator) repeat() {
	if len(c.terms) < 2 {
		return
	}
	step := *c.last()
	c.clear()
	c.terms = append(c.terms, term{kind: result, number: c.result}, step)
	c.equals()
}

func (c *Calculator) backspace() {
	t := c.last()
	switch {
	case t.percent:
		t.percent = false
	case t.kind == blank:
		if len(c.terms) > 1 {
			c.terms = c.terms[:len(c.terms)-1]
		}
	case t.kind == typed && t.decimals == 0:
		t.decimals = -1
	case t.kind == typed && (t.typed >= 10 || t.decimals > 0):
		t.typed /= 10
		if t.decimals > 0 {
			t.decimals--
		}
	default:
		*t = term{op: t.op}
	}
}

func multiplies(op Key) bool { return op == Times || op == Divide }

// calculate returns the value of terms, × and ÷ first, and the value of the
// last product in it. A percentage that is added or subtracted is one of what
// stands before it, so 200 + 10% is 220.
func calculate(terms []term) (total, product Number, err error) {
	op := Plus // between total and product
	product = terms[0].value()
	for i := 1; i < len(terms); i++ {
		t := &terms[i]
		if multiplies(t.op) {
			product, err = apply(t.op, product, t.value())
		} else {
			total, err = apply(op, total, product)
			op, product = t.op, t.value()
			alone := i+1 == len(terms) || !multiplies(terms[i+1].op)
			if t.percent && alone && err == nil {
				product, err = apply(Times, total, product)
			}
		}
		if err != nil {
			return
		}
	}
	total, err = apply(op, total, product)
	return
}

// Err is what went wrong, until the next Clear, Backspace or number.
func (c *Calculator) Err() error { return c.err }

// Display is the big number: the one being typed or the result. After an
// operator, it is what the calculation comes to so far.
func (c *Calculator) Display() string {
	t := c.last()
	switch {
	case c.err != nil:
		return c.err.Error()
	case c.done:
		return c.result.String()
	case t.kind != blank:
		return string(t.append(nil))
	case len(c.terms) == 1:
		return "0"
	}
	total, product, _ := calculate(c.terms[:len(c.terms)-1])
	if multiplies(t.op) {
		return product.String()
	}
	return total.String()
}

// Expression is the calculation: all of it once it is done, and before that
// all but the number being typed. Of a long one it is the end.
func (c *Calculator) Expression() string {
	to := c.text[:0]
	c.last()
	from := max(len(c.terms)-maxShown, 0)
	if from > 0 {
		to = append(to, "…"...)
	}
	for i := from; i < len(c.terms); i++ {
		t := &c.terms[i]
		if i > 0 {
			switch t.op {
			case Plus:
				to = append(to, " + "...)
			case Minus:
				to = append(to, " – "...)
			case Times:
				to = append(to, " × "...)
			case Divide:
				to = append(to, " ÷ "...)
			}
		}
		if i < len(c.terms)-1 || c.done || c.err != nil {
			to = t.append(to)
		}
	}
	if c.done {
		to = append(to, " ="...)
	}
	c.text = to
	return string(to)
}
