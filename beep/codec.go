package beep

import "time"

// The codec turns the numbers into a signal for the amplifier. It is an
// ES8311 on the same I2C lines as the touchscreen. The registers and their
// values are from es8311_init in Espressif's esp-bsp, for 256 clocks a frame,
// 16 bits, and the chip as the master.

const codecAddress = 0x18 // its pin CE is low on this board

// setting is a register and what it gets. With a mask, only those bits
// change.
type setting struct {
	reg, mask, value byte
	wait             time.Duration // afterwards
}

const all = 0xFF

var codecSettings = []setting{
	{0x00, all, 0x1F, 20 * time.Millisecond}, // reset
	{0x00, all, 0x00, 0},
	{0x00, all, 0x80, 0}, // power on

	// The clocks. The numbers are the line {6144000, 24000} of its table, and
	// it has the same ones for the other rates with 256 clocks a frame.
	{0x01, all, 0x3F, 0},
	{0x06, 0x20, 0x00, 0}, // the bit clock isn't upside down
	{0x02, 0xF8, 0x00, 0}, // don't divide or multiply
	{0x03, all, 0x10, 0},  // oversampling when recording,
	{0x04, all, 0x10, 0},  // and when playing
	{0x05, all, 0x00, 0},
	{0x06, 0x1F, 0x03, 0},
	{0x07, 0x3F, 0x00, 0},
	{0x08, all, 0xFF, 0},

	{0x00, 0x40, 0x00, 0}, // the clocks come from the chip
	{0x09, all, 0x0C, 0},  // I2S with 16 bits, in
	{0x0A, all, 0x0C, 0},  // and out

	{0x0D, all, 0x01, 0}, // power for the analog part
	{0x0E, all, 0x02, 0},
	{0x12, all, 0x00, 0}, // power for the converter
	{0x13, all, 0x10, 0}, // the output is on
	{0x1C, all, 0x6A, 0},
	{0x37, all, 0x08, 0}, // no equaliser

	{0x32, all, codecVolume, 0},
}

// codecVolume is in half decibels, with 0xBF for 0 dB: the codec passes the
// sound on as it is, and the app's volume makes it softer. More than 0 dB would
// cut off the loud parts.
const codecVolume = 0xBF

// setCodec writes the settings.
func setCodec(settings []setting, read func(reg byte) (byte, error), write func(reg, value byte) error) error {
	for _, s := range settings {
		v := s.value
		if s.mask != all {
			old, err := read(s.reg)
			if err != nil {
				return err
			}
			v |= old &^ s.mask
		}
		if err := write(s.reg, v); err != nil {
			return err
		}
		time.Sleep(s.wait)
	}
	return nil
}
