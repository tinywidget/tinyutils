// Package beep makes the sound of an alarm, on boards that can.
//
// The sound is a circle of short pieces, tone or silence, which the hardware
// plays again and again by itself.
package beep

import "math"

const (
	frames = 192 // in a piece: 8 ms, or 8 waves of 1000 Hz
	waves  = 8

	beepPieces  = 12 // a beep is this long,
	gapPieces   = 8  // and the silence after it
	beeps       = 4
	pausePieces = 60 // after the last one

	pieces = beeps*(beepPieces+gapPieces) + pausePieces
)

// tone reports whether piece i is one with a tone.
func tone(i int) bool {
	return i < beeps*(beepPieces+gapPieces) && i%(beepPieces+gapPieces) < beepPieces
}

// wave fills a piece with a tone, for both channels. It begins and ends at 0,
// so nothing clicks. A bit of the third harmonic makes it easier to hear from a
// small speaker.
func wave(to []int16) {
	for i := range len(to) / 2 {
		a := 2 * math.Pi * waves * float64(i) / frames
		v := int16(18000*math.Sin(a) + 6000*math.Sin(3*a))
		to[2*i], to[2*i+1] = v, v
	}
}
