package alarms

import (
	"slices"
	"testing"
	"time"
)

func at(s string) time.Time {
	t, err := time.Parse("2006-01-02 15:04:05", s)
	if err != nil {
		panic(err)
	}
	return t
}

// 2026-12-23 is a Wednesday.
func TestNext(t *testing.T) {
	const weekdays = 0b0111110
	for _, c := range []struct {
		a         Alarm
		now, want string
	}{
		{Alarm{7, 0, 0, true}, "2026-12-23 06:59:59", "2026-12-23 07:00:00"},
		{Alarm{7, 0, 0, true}, "2026-12-23 07:00:00", "2026-12-24 07:00:00"},
		{Alarm{7, 0, weekdays, true}, "2026-12-25 08:00:00", "2026-12-28 07:00:00"},
		{Alarm{7, 0, 1 << time.Wednesday, true}, "2026-12-23 08:00:00", "2026-12-30 07:00:00"},
		{Alarm{0, 0, 0, true}, "2026-12-31 23:59:00", "2027-01-01 00:00:00"},
	} {
		if got := c.a.Next(at(c.now)); !got.Equal(at(c.want)) {
			t.Errorf("%v after %s: %v", c.a, c.now, got)
		}
	}
}

// rings steps through a time and returns when something rang.
func rings(s *Set, from, to string, changes int) (all []string) {
	for now := at(from); !now.After(at(to)); now = now.Add(700 * time.Millisecond) {
		if when, due := s.Due(now, changes); due {
			all = append(all, when.Format("02 15:04"))
		}
	}
	return
}

func TestDue(t *testing.T) {
	s := &Set{Alarms: []Alarm{{7, 0, 0, true}, {7, 0, 1<<time.Wednesday | 1<<time.Friday, true}, {8, 30, 127, false}}}
	if got := rings(s, "2026-12-23 06:00:00", "2026-12-26 00:00:00", 1); !slices.Equal(got, []string{"23 07:00", "25 07:00"}) {
		t.Error(got)
	}
	if s.Alarms[0].On || !s.Alarms[1].On {
		t.Error("the wrong one is off")
	}
}

func TestClockJumps(t *testing.T) {
	s := &Set{Alarms: []Alarm{{7, 0, 127, true}, {1, 30, 127, true}, {2, 30, 127, true}}}
	rings(s, "2026-12-23 06:00:00", "2026-12-23 06:10:00", 1)
	// Someone sets the clock.
	if got := rings(s, "2026-12-23 09:00:00", "2026-12-23 09:10:00", 2); got != nil {
		t.Error("rang for a time that never was:", got)
	}
	// Summer time begins: 2:00 becomes 3:00.
	rings(s, "2027-03-14 01:50:00", "2027-03-14 01:59:59", 3)
	if got := rings(s, "2027-03-14 03:00:00", "2027-03-14 03:10:00", 3); !slices.Equal(got, []string{"14 02:30"}) {
		t.Error("the alarm in the hour that is left out:", got)
	}
	// It ends: 2:00 becomes 1:00.
	got := rings(s, "2027-11-07 00:50:00", "2027-11-07 01:59:59", 4)
	got = append(got, rings(s, "2027-11-07 01:00:00", "2027-11-07 03:00:00", 4)...)
	if !slices.Equal(got, []string{"07 01:30", "07 02:30"}) {
		t.Error("the hour that comes twice:", got)
	}
}

func TestEncode(t *testing.T) {
	s := &Set{Alarms: []Alarm{{23, 59, 127, true}, {0, 0, 0, false}}}
	b := s.Encode()
	var back Set
	if back.Decode(b); !slices.Equal(back.Alarms, s.Alarms) {
		t.Error(back.Alarms)
	}
	for _, bad := range [][]byte{nil, {}, {2}, b[:4], {version, 24, 0, 0, 0}, {version, 1, 60, 0, 0}, make([]byte, 999)} {
		if back.Decode(bad); back.Alarms != nil {
			t.Error(bad, back.Alarms)
		}
	}
}
