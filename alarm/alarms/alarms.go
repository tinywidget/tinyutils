// Package alarms knows when alarms have to ring. All times are what a clock on
// the wall shows.
package alarms

import (
	"slices"
	"time"
)

// Alarm rings at a time of day.
type Alarm struct {
	Hour, Minute int
	// Days has a bit for each time.Weekday. With none, the alarm rings once
	// and is then off.
	Days uint8
	On   bool
}

// Max is how many alarms there can be.
const Max = 12

// Next is when it rings next after t, whether it is on or not.
func (a *Alarm) Next(t time.Time) time.Time {
	day := time.Date(t.Year(), t.Month(), t.Day(), a.Hour, a.Minute, 0, 0, time.UTC)
	for !day.After(t) || a.Days != 0 && a.Days>>day.Weekday()&1 == 0 {
		day = day.AddDate(0, 0, 1)
	}
	return day
}

// Set is all alarms, by the time of day.
type Set struct {
	Alarms []Alarm

	last    time.Time // that Due was called for
	changes int       // of the clock, then
}

// Sort puts them in order after a change.
func (s *Set) Sort() {
	slices.SortStableFunc(s.Alarms, func(a, b Alarm) int {
		return (a.Hour*60 + a.Minute) - (b.Hour*60 + b.Minute)
	})
}

// Next is when the next alarm rings after t; ok is false if none is on.
func (s *Set) Next(t time.Time) (next time.Time, ok bool) {
	for i := range s.Alarms {
		if a := &s.Alarms[i]; a.On {
			if n := a.Next(t); !ok || n.Before(next) {
				next, ok = n, true
			}
		}
	}
	return
}

// Due reports whether an alarm has to ring, because its time has come since the
// last call. It turns off those that ring once. changes is clock.Changes: when
// someone sets the clock, the time that this skips doesn't count.
func (s *Set) Due(now time.Time, changes int) (at time.Time, due bool) {
	if s.last.IsZero() || changes != s.changes {
		s.last, s.changes = now, changes
		return at, false
	}
	// At the end of summer time an hour comes twice. Nothing rings again in it.
	if !now.After(s.last) {
		return at, false
	}
	for i := range s.Alarms {
		a := &s.Alarms[i]
		if !a.On {
			continue
		}
		if n := a.Next(s.last); !n.After(now) {
			at, due = n, true
			a.On = a.Days != 0
		}
	}
	s.last = now
	return at, due
}

const version = 1

// Encode is for keep.
func (s *Set) Encode() []byte {
	b := []byte{version}
	for _, a := range s.Alarms {
		on := byte(0)
		if a.On {
			on = 1
		}
		b = append(b, byte(a.Hour), byte(a.Minute), a.Days, on)
	}
	return b
}

// Decode reads what Encode made. From anything else it takes nothing.
func (s *Set) Decode(b []byte) {
	s.Alarms = nil
	if len(b)%4 != 1 || b[0] != version || len(b) > 1+4*Max {
		return
	}
	for b = b[1:]; len(b) > 0; b = b[4:] {
		if b[0] > 23 || b[1] > 59 || b[2] > 127 || b[3] > 1 {
			s.Alarms = nil
			return
		}
		s.Alarms = append(s.Alarms, Alarm{int(b[0]), int(b[1]), b[2], b[3] == 1})
	}
}
