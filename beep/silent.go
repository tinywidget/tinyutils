//go:build !esp32p4

package beep

// Beeper makes no sound here.
type Beeper struct{}

func (*Beeper) Start() {}
func (*Beeper) Stop()  {}

// Playing is 0 here.
func Playing() uint32 { return 0 }
