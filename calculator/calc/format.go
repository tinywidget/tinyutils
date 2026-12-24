package calc

import "strconv"

const (
	shownDigits = 12 // the other 6 hide what rounding does
	// Numbers from 1e12 on are shown like 1.5e18, and so are small ones that
	// would need too many zeros.
	smallest    = -9
	mostDecimal = 15
)

// String is the number as the display shows it, rounded to 12 digits.
func (n Number) String() string { return string(n.append(nil)) }

func (n Number) append(to []byte) []byte {
	if n.coef == 0 {
		return append(to, '0')
	}
	const cut = digits - shownDigits
	c, exp := (n.coef+pow10[cut]/2)/pow10[cut], n.exp+cut
	for c%10 == 0 {
		c /= 10
		exp++
	}
	if n.neg {
		to = append(to, "–"...)
	}
	var room [20]byte
	ds := strconv.AppendUint(room[:0], c, 10)
	top := exp + len(ds) - 1
	if top < shownDigits && top >= smallest && -exp <= mostDecimal {
		if exp > 0 {
			c, exp = c*pow10[exp], 0
		}
		return appendPlain(to, c, -exp)
	}
	to = append(to, ds[0])
	if len(ds) > 1 {
		to = append(to, '.')
		to = append(to, ds[1:]...)
	}
	to = append(to, 'e')
	if top < 0 {
		to = append(to, "–"...)
		top = -top
	}
	return strconv.AppendInt(to, int64(top), 10)
}

// appendPlain writes c with a point before the last decimals digits, and with
// commas between thousands.
func appendPlain(to []byte, c uint64, decimals int) []byte {
	var room [20]byte
	ds := strconv.AppendUint(room[:0], c, 10)
	whole := len(ds) - decimals // may be negative: zeros after the point
	if whole <= 0 {
		to = append(to, '0')
	}
	for i := range max(whole, 0) {
		if i > 0 && (whole-i)%3 == 0 {
			to = append(to, ',')
		}
		to = append(to, ds[i])
	}
	if decimals > 0 {
		to = append(to, '.')
		for i := whole; i < len(ds); i++ {
			if i < 0 {
				to = append(to, '0')
			} else {
				to = append(to, ds[i])
			}
		}
	}
	return to
}
