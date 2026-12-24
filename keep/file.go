//go:build !tinygo

package keep

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
)

// Default is a folder in the user's settings.
func Default() Flash {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	return Folder(filepath.Join(dir, "tinyutils"))
}

// Folder has a file for each sector.
type Folder string

func (f Folder) name(n int) string { return filepath.Join(string(f), "sector"+strconv.Itoa(n)) }

func (f Folder) Read(n int, p []byte) error {
	for i := range p {
		p[i] = 0xFF
	}
	b, err := os.ReadFile(f.name(n))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	copy(p, b)
	return err
}

func (f Folder) Erase(n int) error {
	err := os.Remove(f.name(n))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func (f Folder) Write(n int, p []byte) error {
	if err := os.MkdirAll(string(f), 0o700); err != nil {
		return err
	}
	return os.WriteFile(f.name(n), p, 0o600)
}
