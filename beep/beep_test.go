package beep

import "testing"

func TestWave(t *testing.T) {
	p := make([]int16, 2*frames)
	wave(p)
	// Where one piece ends, the next has to go on without a jump.
	step := int(p[2]) - int(p[0])
	if p[0] != 0 || step <= 0 || int(p[0])-int(p[len(p)-2]) > 2*step {
		t.Error("it clicks:", p[0], p[2], p[len(p)-2])
	}
	loud := int16(0)
	for i := range frames {
		if p[2*i] != p[2*i+1] {
			t.Fatal("the channels differ")
		}
		loud = max(loud, p[2*i])
	}
	if loud < 12000 || loud > 32000 {
		t.Error("loudest", loud)
	}
	if frames/waves != 24 { // frames in a wave, at 24000 a second
		t.Error("not 1000 Hz")
	}
	on := 0
	for i := range pieces {
		if tone(i) {
			on++
		}
	}
	if on != beeps*beepPieces || !tone(0) || tone(pieces-1) {
		t.Error("the pattern is wrong:", on)
	}
}

func TestClock(t *testing.T) {
	d, ok := dividerFor(24000)
	if !ok || d.whole != 6 { // 40 MHz to 6.144 MHz
		t.Error(d, ok)
	}
}
