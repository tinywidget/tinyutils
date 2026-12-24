//go:build esp32p4

package keep

import (
	"errors"
	"runtime/interrupt"
	"unsafe"
)

// The chip's ROM has functions for the flash. TinyGo 0.45 uses them on other
// ESP32 chips, but not on this one. Their addresses are in
// targets/jc4880p443.ld, for chip revisions below 3.

//export esp_rom_spiflash_read
func romRead(addr uint32, data *uint32, n uint32) int32

//export esp_rom_spiflash_write
func romWrite(addr uint32, data *uint32, n uint32) int32

//export esp_rom_spiflash_erase_sector
func romErase(sector uint32) int32

//export esp_rom_spiflash_unlock
func romUnlock() int32

type romChip struct{ id, chipSize, blockSize, sectorSize, pageSize, statusMask uint32 }

//go:extern rom_spiflash_legacy_data
var romData *romChip

const (
	flashSize = 16 << 20
	// This is the end of an area that the maker's firmware leaves blank. Behind
	// it are settings of that firmware, and in the last two sectors those of
	// tinyweather. Sector 0 is here and the others go down from it, so that a
	// new slot doesn't move the old ones. There is room down to 0xD20.
	top = 0xF8F
)

var errFlash = errors.New("the flash did not answer")

// Default is far behind the program in the board's flash.
func Default() Flash { return rom{} }

type rom struct{}

// words is between the ROM, which wants whole words, and the caller.
var words [256]uint32

func bytesOf() []byte { return unsafe.Slice((*byte)(unsafe.Pointer(&words[0])), 4*len(words)) }

// The CPU gets its program from the same flash, so nothing else may run
// during these calls: they are in ROM, and interrupts are off.

func (rom) Read(n int, p []byte) error {
	defer clear(words[:])
	for at := 0; at < len(p); at += 4 * len(words) {
		state := interrupt.Disable()
		romData.chipSize = flashSize
		res := romRead(uint32((top-n)*sectorSize+at), &words[0], uint32(4*len(words)))
		interrupt.Restore(state)
		if res != 0 {
			return errFlash
		}
		copy(p[at:], bytesOf())
	}
	return nil
}

func (rom) Erase(n int) error {
	state := interrupt.Disable()
	romData.chipSize = flashSize
	romUnlock()
	res := romErase(uint32(top - n))
	interrupt.Restore(state)
	if res != 0 {
		return errFlash
	}
	return nil
}

func (rom) Write(n int, p []byte) error {
	defer clear(words[:])
	for at := 0; at < len(p); at += 4 * len(words) {
		size := copy(bytesOf(), p[at:])
		state := interrupt.Disable()
		romData.chipSize = flashSize
		romUnlock()
		res := romWrite(uint32((top-n)*sectorSize+at), &words[0], uint32(size))
		interrupt.Restore(state)
		if res != 0 {
			return errFlash
		}
	}
	return nil
}
