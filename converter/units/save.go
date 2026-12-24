package units

// What is saved is the version, the sign and then strings: what was typed, the
// category, and for each category its name and two symbols. So units and
// categories can be added or move, and what a newer program doesn't know is
// left out.
const version = 1

// Save returns what Load needs.
func (c *Converter) Save() []byte {
	b := []byte{version, 0}
	if c.negative {
		b[1] = 1
	}
	b = appendString(b, c.typed)
	b = appendString(b, c.Kind().Name)
	for i := range Categories {
		k := &Categories[i]
		b = appendString(b, k.Name)
		b = appendString(b, k.Units[c.pairs[i][0]].Symbol)
		b = appendString(b, k.Units[c.pairs[i][1]].Symbol)
	}
	return b
}

// Load makes a Converter from what Save returned. If that is damaged, it is a
// new one.
func Load(b []byte) *Converter {
	c := New()
	if len(b) < 2 || b[0] != version || b[1] > 1 {
		return c
	}
	negative, rest := b[1] == 1, b[2:]
	next := func() (s string, ok bool) {
		if len(rest) == 0 {
			return "", false
		}
		end := 1 + int(rest[0])
		if len(rest) < end {
			return "", false
		}
		s, rest = string(rest[1:end]), rest[end:]
		return s, true
	}
	typed, ok1 := next()
	name, ok2 := next()
	if !ok1 || !ok2 || !valid(typed) {
		return c
	}
	for len(rest) > 0 {
		category, _ := next()
		from, _ := next()
		to, ok := next()
		if !ok {
			return New()
		}
		i := named(category)
		if i < 0 {
			continue
		}
		p := pair{Categories[i].find(from), Categories[i].find(to)}
		if p[0] >= 0 && p[1] >= 0 && p[0] != p[1] {
			c.pairs[i] = p
		}
	}
	c.typed, c.negative = typed, negative
	c.Category = max(named(name), 0)
	return c
}

func named(category string) int {
	for i := range Categories {
		if Categories[i].Name == category {
			return i
		}
	}
	return -1
}

// valid reports whether someone could have typed s.
func valid(s string) bool {
	got := "0"
	for _, r := range s {
		if r != '.' && (r < '0' || r > '9') {
			return false
		}
		got = add(got, Key(r))
	}
	return got == s
}

func appendString(b []byte, s string) []byte {
	return append(append(b, byte(len(s))), s...)
}
