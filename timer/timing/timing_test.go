package timing

import (
	"testing"
	"time"
)

// clock is a pretend one.
type clock struct{ time.Time }

func (c *clock) pass(d time.Duration) { c.Time = c.Add(d) }

func newClock() *clock { return &clock{time.Unix(1000, 0)} }

func same[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s: %v, want %v", what, got, want)
	}
}

func TestTimer(t *testing.T) {
	c := newClock()
	var m Timer
	same(t, "set", m.Set(), false)
	same(t, "ended", m.Ended(c.Time), false)
	m.Start(c.Time, 0)
	same(t, "set to 0", m.Set(), false)

	m.Start(c.Time, time.Minute)
	c.pass(20*time.Second + time.Nanosecond)
	same(t, "left", m.Left(c.Time), 40*time.Second-time.Nanosecond)
	same(t, "running", m.Running(c.Time), true)

	m.Pause(c.Time)
	c.pass(time.Hour)
	same(t, "left while paused", m.Left(c.Time), 40*time.Second-time.Nanosecond)
	same(t, "running while paused", m.Running(c.Time), false)
	same(t, "ended while paused", m.Ended(c.Time), false)
	m.Pause(c.Time) // twice does no harm
	m.Resume(c.Time)
	m.Resume(c.Time)
	same(t, "left after resume", m.Left(c.Time), 40*time.Second-time.Nanosecond)

	// Nobody asks for a long time.
	c.pass(100 * time.Second)
	same(t, "ended", m.Ended(c.Time), true)
	same(t, "left at the end", m.Left(c.Time), 0)
	same(t, "since", m.Since(c.Time), 60*time.Second+time.Nanosecond)
	m.Pause(c.Time)
	same(t, "paused after the end", m.Paused(), false)
	same(t, "length", m.Length(), time.Minute)
	m.Cancel()
	same(t, "set after cancel", m.Set(), false)
	same(t, "since after cancel", m.Since(c.Time), 0)
}

func TestTimerEndsOnTime(t *testing.T) {
	c := newClock()
	var m Timer
	m.Start(c.Time, time.Second)
	c.pass(time.Second - 1)
	same(t, "just before", m.Ended(c.Time), false)
	c.pass(1)
	same(t, "at the end", m.Ended(c.Time), true)
	same(t, "since", m.Since(c.Time), 0)
}

func TestStopwatch(t *testing.T) {
	c := newClock()
	var s Stopwatch
	s.Lap(c.Time)
	same(t, "laps before the start", s.Laps(), 0)
	s.Start(c.Time)
	c.pass(1500 * time.Millisecond)
	s.Lap(c.Time)
	c.pass(time.Second)
	s.Start(c.Time) // it is running already
	s.Stop(c.Time)
	s.Stop(c.Time)
	c.pass(time.Hour)
	same(t, "stopped", s.Elapsed(c.Time), 2500*time.Millisecond)
	s.Lap(c.Time)
	same(t, "laps while stopped", s.Laps(), 1)
	s.Start(c.Time)
	c.pass(500 * time.Millisecond)
	s.Lap(c.Time)
	same(t, "after a break", s.Elapsed(c.Time), 3*time.Second)
	took, total := s.LapAt(1)
	same(t, "lap 2", took, 1500*time.Millisecond)
	same(t, "total", total, 3*time.Second)
	for range 200 {
		s.Lap(c.Time)
	}
	same(t, "most laps", s.Laps(), MostLaps)
	s.Reset()
	same(t, "reset", s, Stopwatch{})
}

func TestAppend(t *testing.T) {
	for _, test := range []struct {
		d                 time.Duration
		short, hundredths string
	}{
		{0, "0:00", "0:00.00"},
		{9999 * time.Millisecond, "0:09", "0:09.99"},
		{65*time.Second + 70*time.Millisecond, "1:05", "1:05.07"},
		{time.Hour - 1, "59:59", "59:59.99"},
		{25*time.Hour + 61*time.Second, "25:01:01", "25:01:01.00"},
	} {
		same(t, "short", string(Append(nil, test.d)), test.short)
		same(t, "hundredths", string(AppendHundredths(nil, test.d)), test.hundredths)
	}
}
