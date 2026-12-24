//go:build esp32s3

package keep

import "machine"

// Default is at the end of what TinyGo leaves for data, which is always at the
// same place, however big the program is.
func Default() Flash { return device{} }

type device struct{}

// at is where a sector begins. They go down from the end, so that a new slot
// doesn't move the old ones.
func at(n int) int64 { return machine.Flash.Size() - int64(n+1)*sectorSize }

func (device) Read(n int, p []byte) error {
	_, err := machine.Flash.ReadAt(p, at(n))
	return err
}

func (device) Erase(n int) error {
	return machine.Flash.EraseBlocks(at(n)/sectorSize, 1)
}

func (device) Write(n int, p []byte) error {
	_, err := machine.Flash.WriteAt(p, at(n))
	return err
}
