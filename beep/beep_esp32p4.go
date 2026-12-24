//go:build esp32p4

package beep

import (
	"device/esp"
	"device/riscv"
	"machine"
	"unsafe"
)

const (
	pieceSize      = 4 * frames
	descriptorSize = 16 // 12 bytes, and some room
	lineSize       = 64 // of the cache

	// uncached is where the same SRAM can be reached without the processor's
	// cache, which the DMA doesn't see.
	uncached = 0x40000000

	ownedByDMA = 1 << 31
	endOfBlock = 1 << 30
)

// memory has the descriptors, a piece of tone and one of silence. It is not on
// the heap, so that an alarm never fails for want of memory.
var memory [pieces*descriptorSize + 2*pieceSize + 2*lineSize]byte

type descriptor struct{ control, buffer, next uint32 }

// Beeper is a signal for the timer and the alarm clock.
type Beeper struct{ on bool }

// Start starts beeping. Call it on the app's goroutine, because the sound chip
// shares its wires with the touchscreen.
func (b *Beeper) Start() {
	if b.on {
		return
	}
	pinAmp.Configure(machine.PinConfig{Mode: machine.PinOutput})
	pinAmp.Low() // no crackling while everything starts
	if err := startI2S(link()); err != nil {
		println("no sound:", err.Error())
		return
	}
	if err := setCodec(codecSettings, readCodec, writeCodec); err != nil {
		println("no sound: the sound chip doesn't answer")
		stopI2S()
		return
	}
	b.on = true
	pinAmp.High()
}

// Stop stops it.
func (b *Beeper) Stop() {
	if b.on {
		b.on = false
		pinAmp.Low()
		stopI2S()
	}
}

// Playing returns where in memory the hardware is, for a test on the board.
func Playing() uint32 { return esp.AHB_DMA.GetOUT_EOF_DES_ADDR_CH0() }

// link makes the circle, and returns its address.
func link() uint32 {
	base := (uintptr(unsafe.Pointer(&memory[0])) + lineSize - 1) &^ (lineSize - 1)
	loud := (base + pieces*descriptorSize + lineSize - 1) &^ (lineSize - 1)
	silent := loud + pieceSize
	// The cache mustn't write anything back over this later.
	machine.CacheInvalidateL1(base, silent+pieceSize-base)
	wave((*[2 * frames]int16)(unsafe.Pointer(loud + uncached))[:])
	clear((*[2 * frames]int16)(unsafe.Pointer(silent + uncached))[:])
	for i := range pieces {
		d := descriptor{
			control: pieceSize | pieceSize<<12 | endOfBlock | ownedByDMA,
			buffer:  uint32(silent),
			next:    uint32(base) + uint32((i+1)%pieces)*descriptorSize,
		}
		if tone(i) {
			d.buffer = uint32(loud)
		}
		*(*descriptor)(unsafe.Pointer(base + uncached + uintptr(i)*descriptorSize)) = d
	}
	riscv.Asm("fence")
	return uint32(base)
}
