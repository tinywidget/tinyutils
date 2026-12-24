// Package clock knows the time of day. The boards have no clock that goes on
// without power, so the time is unknown until Wi-Fi or a person tells it.
package clock

import (
	"encoding/binary"
	"errors"
	"net"
	"time"
)

var (
	// Mono is the time since some moment. Tests change it.
	Mono = time.Now

	ahead time.Duration // of UTC over Mono
	known bool
	zone  = -1

	// Changes counts how often the clock was put to another time, so that
	// nobody takes a jump for time that has passed.
	Changes int
)

// Set tells the time, as UTC.
func Set(utc time.Time) { ahead, known = utc.Sub(Mono()), true; Changes++ }

// SetLocal tells the time in the present zone. If there is no zone, it is UTC.
func SetLocal(wall time.Time) {
	offset := 0
	if zone >= 0 {
		// The offset depends on the time it is for. The second try is right
		// except in the hour in which the clocks change.
		offset = Zones[zone].Offset(wall.Add(-minutes(Zones[zone].Standard)))
		offset = Zones[zone].Offset(wall.Add(-minutes(offset)))
	}
	Set(wall.Add(-minutes(offset)))
}

// Forget makes the time unknown.
func Forget() { known = false }

// Known reports whether the time is known.
func Known() bool { return known }

// UTC is the time in UTC, if it is known.
func UTC() (t time.Time, ok bool) { return Mono().Add(ahead).UTC().Round(0), known }

// Now is what a clock on the wall shows, if the time is known. The result says
// UTC, but its hours and its date are local.
func Now() (t time.Time, ok bool) {
	t, ok = UTC()
	if zone >= 0 {
		t = t.Add(minutes(Zones[zone].Offset(t)))
	}
	return t, ok
}

func minutes(n int) time.Duration { return time.Duration(n) * time.Minute }

// ZoneIndex returns the index in Zones of the present one, or -1.
func ZoneIndex() int { return zone }

// SetZone changes it.
func SetZone(i int) { zone = i; Changes++ }

// ZoneNamed finds a zone, or returns -1.
func ZoneNamed(name string) int {
	for i := range Zones {
		if Zones[i].Name == name {
			return i
		}
	}
	return -1
}

// Append writes the hours and minutes of t to to, such as 14:05 or 2:05 PM.
func Append(to []byte, t time.Time, twelve bool) []byte {
	h, m := t.Hour(), t.Minute()
	suffix := ""
	if twelve {
		suffix = " AM"
		if h >= 12 {
			suffix = " PM"
		}
		h = (h+11)%12 + 1
	}
	if h >= 10 {
		to = append(to, byte('0'+h/10))
	} else if !twelve {
		to = append(to, '0')
	}
	to = append(to, byte('0'+h%10), ':', byte('0'+m/10), byte('0'+m%10))
	return append(to, suffix...)
}

// Server is asked for the time.
const Server = "pool.ntp.org:123"

var errAnswer = errors.New("the time server's answer makes no sense")

// Fetch asks a time server for the time, over the network of package net. It
// takes up to a few seconds. The result is how far UTC is ahead of Mono, for
// Correct.
func Fetch() (time.Duration, error) {
	c, err := net.Dial("udp", Server)
	if err != nil {
		return 0, err
	}
	defer c.Close()
	var p [48]byte
	p[0] = 4<<3 | 3 // version 4, from a client
	sent := Mono()
	// The server sends this back, which shows that the answer is to this question.
	stamp := uint64(sent.UnixNano()) | 1
	binary.BigEndian.PutUint64(p[40:], stamp)
	c.SetDeadline(time.Now().Add(4 * time.Second))
	if _, err := c.Write(p[:]); err != nil {
		return 0, err
	}
	n, err := c.Read(p[:])
	if err != nil {
		return 0, err
	}
	return answer(p[:n], stamp, sent, Mono())
}

func answer(p []byte, stamp uint64, sent, got time.Time) (time.Duration, error) {
	// Leap 3 and stratum 0 mean that the server doesn't know the time either.
	if len(p) < 48 || p[0]&7 != 4 || p[0]>>6 == 3 || p[1] == 0 || binary.BigEndian.Uint64(p[24:]) != stamp {
		return 0, errAnswer
	}
	const from1900 = 2208988800
	// Its 32 bits of seconds end in 2036; then they start at 0 again.
	s := int64(binary.BigEndian.Uint32(p[40:])) - from1900
	if s < 0 {
		s += 1 << 32
	}
	ns := int64(binary.BigEndian.Uint32(p[44:])) * 1e9 >> 32
	return time.Unix(s, ns).Add(got.Sub(sent) / 2).Sub(got), nil
}

// Correct takes over what Fetch returned.
func Correct(by time.Duration) {
	if !known || (by-ahead).Abs() > 30*time.Second {
		Changes++
	}
	ahead, known = by, true
}
