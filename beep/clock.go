package beep

// divider is how the chip makes the codec's clock (MCLK) from its crystal: it
// divides by whole + num/den, in a pattern that it gets as x, y, z and yn1.
type divider struct{ whole, x, y, z, yn1 uint32 }

const (
	crystal = 40_000_000 // Hz
	mclk    = 256        // for each frame; the codec wants it that way
	bclk    = 32         // two samples of 16 bits
)

// dividerFor is i2s_ll_tx_set_mclk of ESP-IDF, for clocks that come out
// even; ok is false for the others.
func dividerFor(rate uint32) (d divider, ok bool) {
	want := rate * mclk
	num, den := crystal%want, want
	for a, b := num, den; ; a, b = b, a%b { // the greatest common divisor
		if b == 0 {
			num, den = num/a, den/a
			break
		}
	}
	d.whole = crystal / want
	if d.whole < 2 || den > 511 { // the fields have 9 bits
		return d, false
	}
	if num == 0 {
		d.y = 1
		return d, true
	}
	if num*2 > den {
		d.yn1 = 1
		num = den - num
	}
	d.x, d.y, d.z = den/num-1, den%num, num
	return d, true
}
