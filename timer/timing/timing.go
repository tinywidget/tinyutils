// Package timing has a timer and a stopwatch, without a screen. They count
// nothing: they remember when they began, and are asked with the time it is
// now. So it doesn't matter how often, or how late, someone asks.
package timing

import (
	"strconv"
	"time"
)

// Timer counts down once.
type Timer struct {
	length time.Duration // 0 if it isn't set
	paused bool
	left   time.Duration // while paused
	end    time.Time     // while not paused
}

// Start begins to count down from d.
func (t *Timer) Start(now time.Time, d time.Duration) {
	if d > 0 {
		*t = Timer{length: d, end: now.Add(d)}
	}
}

// Cancel puts an end to it, also after it has ended.
func (t *Timer) Cancel() { *t = Timer{} }

// Pause stops it for now. It does nothing if the timer has ended.
func (t *Timer) Pause(now time.Time) {
	if t.Running(now) {
		t.left, t.paused = t.Left(now), true
	}
}

// Resume goes on after a Pause.
func (t *Timer) Resume(now time.Time) {
	if t.paused {
		t.end, t.paused = now.Add(t.left), false
	}
}

// Length is what it started from, or 0 without a timer.
func (t *Timer) Length() time.Duration { return t.length }

// Set reports whether there is a timer: running, paused or ended.
func (t *Timer) Set() bool { return t.length > 0 }

func (t *Timer) Paused() bool { return t.paused }

func (t *Timer) Running(now time.Time) bool { return t.Set() && !t.paused && now.Before(t.end) }

func (t *Timer) Ended(now time.Time) bool { return t.Set() && !t.paused && !now.Before(t.end) }

// Left is how long it still takes.
func (t *Timer) Left(now time.Time) time.Duration {
	switch {
	case t.paused:
		return t.left
	case t.Running(now):
		return t.end.Sub(now)
	}
	return 0
}

// Since is how long ago it ended.
func (t *Timer) Since(now time.Time) time.Duration {
	if t.Ended(now) {
		return now.Sub(t.end)
	}
	return 0
}

// MostLaps is how many laps a Stopwatch keeps.
const MostLaps = 99

// Stopwatch counts up.
type Stopwatch struct {
	running bool
	began   time.Time     // the last Start
	before  time.Duration // from earlier Starts
	laps    [MostLaps]time.Duration
	n       int
}

func (s *Stopwatch) Running() bool { return s.running }

// Elapsed is how long it has been running.
func (s *Stopwatch) Elapsed(now time.Time) time.Duration {
	if s.running {
		return s.before + now.Sub(s.began)
	}
	return s.before
}

// Start begins, or goes on after a Stop.
func (s *Stopwatch) Start(now time.Time) {
	if !s.running {
		s.running, s.began = true, now
	}
}

func (s *Stopwatch) Stop(now time.Time) { s.before, s.running = s.Elapsed(now), false }

// Reset stops it, and forgets the time and the laps.
func (s *Stopwatch) Reset() { *s = Stopwatch{} }

// Lap ends a lap and begins the next. It does nothing while the stopwatch
// stands still or has MostLaps.
func (s *Stopwatch) Lap(now time.Time) {
	if s.running && s.n < MostLaps {
		s.laps[s.n] = s.Elapsed(now)
		s.n++
	}
}

// Laps is how many laps there are.
func (s *Stopwatch) Laps() int { return s.n }

// LapAt returns how long lap i took, counted from 0, and the time at its end.
func (s *Stopwatch) LapAt(i int) (took, total time.Duration) {
	took, total = s.laps[i], s.laps[i]
	if i > 0 {
		took -= s.laps[i-1]
	}
	return
}

// Append writes d like 1:05:09 or 5:09, cutting off what is less than a
// second.
func Append(to []byte, d time.Duration) []byte {
	s := int(d / time.Second)
	if s >= 3600 {
		to = strconv.AppendInt(to, int64(s/3600), 10)
		return two(two(to, ':', s/60%60), ':', s%60)
	}
	return two(strconv.AppendInt(to, int64(s/60), 10), ':', s%60)
}

// AppendHundredths writes d like 5:09.42.
func AppendHundredths(to []byte, d time.Duration) []byte {
	return two(Append(to, d), '.', int(d/(10*time.Millisecond)%100))
}

func two(to []byte, before byte, n int) []byte {
	return append(to, before, byte('0'+n/10), byte('0'+n%10))
}
