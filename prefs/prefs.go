// Package prefs is what the person chose for all apps. It survives a restart.
package prefs

import (
	"tinyutils/clock"
	"tinyutils/keep"
)

// Prefs is all of it.
type Prefs struct {
	Dark       bool
	TwelveHour bool
	Zone       string // the name of one of clock.Zones, or ""
	// The network to join. The password isn't encrypted where it is stored.
	SSID, Password string
}

// Now is what holds now. Call Save after a change.
var Now Prefs

// Load reads the preferences at the start.
func Load() {
	Now, _ = decode(keep.Load(keep.Settings))
	clock.SetZone(clock.ZoneNamed(Now.Zone))
}

// Save stores them soon.
func Save() { keep.Later(keep.Settings, encode) }

// SaveNow stores them at once. It is for a password that was forgotten.
func SaveNow() error { return keep.Save(keep.Settings, encode()) }

const version = 1

func encode() []byte {
	var flags byte
	if Now.Dark {
		flags |= 1
	}
	if Now.TwelveHour {
		flags |= 2
	}
	b := []byte{version, flags}
	for _, s := range [...]string{Now.Zone, Now.SSID, Now.Password} {
		b = append(b, byte(len(s))) // none is near 256 bytes long
		b = append(b, s...)
	}
	return b
}

func decode(b []byte) (p Prefs, ok bool) {
	if len(b) < 2 || b[0] != version {
		return p, false
	}
	p.Dark, p.TwelveHour = b[1]&1 != 0, b[1]&2 != 0
	b = b[2:]
	for _, s := range [...]*string{&p.Zone, &p.SSID, &p.Password} {
		if len(b) == 0 || len(b) < 1+int(b[0]) {
			return Prefs{}, false
		}
		end := 1 + int(b[0]) // not a byte, which 255 would make 0
		*s = string(b[1:end])
		b = b[end:]
	}
	return p, true
}
