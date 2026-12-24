// Package keep stores what the apps have to know after a restart: in the
// board's flash, or in files on a PC. Each app has a slot of its own.
//
// Nothing is encrypted, not even the Wi-Fi password in the slot Settings.
package keep

import (
	"bytes"
	"encoding/binary"
	"errors"
	"time"
)

// Slot is a place for one value. The numbers are places in the flash, so new
// ones go to the end.
type Slot uint8

const (
	Settings Slot = iota
	Alarms
	Notes
	Game2048
	Sudoku
	Solitaire
	Minesweeper
	Converter
	slots
)

// Flash is memory that is erased by the sector and written once after that.
// Erased bytes are 0xFF.
type Flash interface {
	Read(sector int, p []byte) error
	Erase(sector int) error
	// Write writes p to the start of an erased sector. Its length is a
	// multiple of 4.
	Write(sector int, p []byte) error
}

const (
	// Sectors is how many sectors all slots need.
	Sectors = 2 * int(slots)

	sectorSize = 4096
	header     = 4 + 4 + 4 // magic, a number that counts up, the length
	// Max is the longest value, in bytes.
	Max = sectorSize - header - 4 // for the checksum

	magic = "TUt1"
)

var (
	// ErrForeign means that something else is stored where a value should go.
	ErrForeign = errors.New("the memory for this holds something else")
	errLong    = errors.New("this is too long to be saved")
	errWrite   = errors.New("the memory didn't take it")
)

// flash is a pretend one until Use, so that tests change nothing.
var flash Flash = &Memory{}

// Use changes where the values are, before anything is loaded.
func Use(f Flash) {
	flash = f
	waiting = [slots]func() []byte{}
}

// Hold calls f while the display goes on without the processor, if the board
// can do that. Erasing stops everything for about 15 ms, and without Hold the
// Guition's screen flashes white then.
var Hold = func(f func()) { f() }

// buf is for a sector. It is here because later there may be no free piece of
// memory on the board that is big enough. Only the app's goroutine uses it.
var buf [sectorSize]byte

// look reads both sectors of a slot, and leaves the newest record in buf. used
// is its sector, or -1.
func look(s Slot) (used int, seq uint32, err error) {
	used = -1
	foreign := false
	for i := range 2 {
		sector := 2*int(s) + i
		if err := flash.Read(sector, buf[:]); err != nil {
			return -1, 0, err
		}
		n, ok := check(buf[:])
		if ok {
			if used < 0 || int32(n-seq) > 0 {
				used, seq = sector, n
			}
			continue
		}
		// A record that was cut off still has the magic.
		if string(buf[:4]) != magic && !blank(buf[:]) {
			foreign = true
		}
	}
	if used < 0 {
		if foreign {
			return -1, 0, ErrForeign
		}
		return -1, 0, nil
	}
	if used%2 == 0 { // buf has the other one
		err = flash.Read(used, buf[:])
	}
	return used, seq, err
}

func blank(p []byte) bool {
	for _, b := range p {
		if b != 0xFF {
			return false
		}
	}
	return true
}

func check(p []byte) (seq uint32, ok bool) {
	n := binary.LittleEndian.Uint32(p[8:])
	if string(p[:4]) != magic || n > Max {
		return 0, false
	}
	end := header + int(n)
	return binary.LittleEndian.Uint32(p[4:]), checksum(p[:end]) == binary.LittleEndian.Uint32(p[end:])
}

func value() []byte { return buf[header : header+binary.LittleEndian.Uint32(buf[8:])] }

// Load returns the value of a slot, or nil if there is none.
func Load(s Slot) []byte {
	used, _, err := look(s)
	defer clear(buf[:]) // it may have had a password in it
	if err != nil || used < 0 {
		return nil
	}
	return bytes.Clone(value())
}

// Save stores a value at once, which stops everything for up to a few tenths
// of a second. The one before stays until the new one is complete, so nothing
// is lost if the power goes.
func Save(s Slot, v []byte) error {
	if len(v) > Max {
		return errLong
	}
	defer clear(buf[:])
	used, seq, err := look(s)
	if err != nil {
		return err
	}
	if used >= 0 && bytes.Equal(value(), v) {
		return nil
	}
	to := 2 * int(s)
	if used == to {
		to++
	}
	rec := append(buf[:0], magic...)
	rec = binary.LittleEndian.AppendUint32(rec, seq+1)
	rec = binary.LittleEndian.AppendUint32(rec, uint32(len(v)))
	rec = append(rec, v...)
	sum := checksum(rec)
	rec = binary.LittleEndian.AppendUint32(rec, sum)
	for len(rec)%4 != 0 {
		rec = append(rec, 0xFF)
	}
	Hold(func() {
		if err = flash.Erase(to); err == nil {
			err = flash.Write(to, rec)
		}
	})
	if err != nil {
		return err
	}
	if err := flash.Read(to, buf[:]); err != nil {
		return err
	}
	if got, ok := check(buf[:]); !ok || got != seq+1 {
		return errWrite
	}
	if s == Settings && used >= 0 {
		// A password that was forgotten has to be really gone.
		Hold(func() { err = flash.Erase(used) })
		return err
	}
	return nil
}

// checksum is crc32.ChecksumIEEE, without the 8 KB of tables that one makes.
func checksum(p []byte) uint32 {
	c := ^uint32(0)
	for _, b := range p {
		c ^= uint32(b)
		for range 8 {
			c = c>>1 ^ 0xEDB88320&-(c&1)
		}
	}
	return ^c
}

// quiet is how long nothing may have changed before it is saved, so that the
// screen doesn't stop in the middle of a move.
const quiet = 1500 * time.Millisecond

var (
	waiting [slots]func() []byte
	since   time.Time
	fresh   bool // Later was called after the last Tick

	// Failed is called if something could not be saved after Later.
	Failed = func(error) {}
)

// Later saves what v returns once nothing has changed for a moment. The apps
// call it after every change, on the app's goroutine.
func Later(s Slot, v func() []byte) {
	waiting[s] = v
	fresh = true
}

// Tick does the work of Later. The main loop calls it often.
func Tick(now time.Time) {
	if fresh {
		fresh, since = false, now
		return
	}
	if now.Sub(since) < quiet {
		return
	}
	for s, v := range waiting {
		if v != nil { // one at a time, with a frame between them
			waiting[s] = nil
			if err := Save(Slot(s), v()); err != nil {
				Failed(err)
			}
			return
		}
	}
}

// Flush saves all that is waiting, before the program ends.
func Flush() {
	for s, v := range waiting {
		if v != nil {
			waiting[s] = nil
			if err := Save(Slot(s), v()); err != nil {
				Failed(err)
			}
		}
	}
}

// Memory is a pretend Flash. It checks that it is used like a real one.
type Memory struct {
	data   [Sectors][]byte // nil is erased
	Erased int             // how often a sector was
}

func (m *Memory) Read(sector int, p []byte) error {
	for i := range p {
		p[i] = 0xFF
	}
	copy(p, m.data[sector])
	return nil
}

func (m *Memory) Erase(sector int) error {
	m.Erased++
	m.data[sector] = nil
	return nil
}

func (m *Memory) Write(sector int, p []byte) error {
	if m.data[sector] != nil || len(p)%4 != 0 || len(p) > sectorSize {
		return errWrite
	}
	m.data[sector] = bytes.Clone(p)
	return nil
}
