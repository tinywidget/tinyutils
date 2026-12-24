package wifi

import (
	"errors"
	"strings"
	"testing"
	"time"

	"tinyutils/clock"
	"tinyutils/keep"
	"tinyutils/prefs"
)

// bench runs the jobs of a Keeper one by one, without goroutines.
type bench struct {
	*Keeper
	radio  *Fake
	now    time.Time
	posted []func()
	asked  int   // how often for the time
	fail   error // of the time server
}

func start(t *testing.T) *bench {
	keep.Use(&keep.Memory{})
	prefs.Load()
	clock.Forget()
	b := &bench{radio: &Fake{}, now: time.Unix(1e9, 0)}
	b.Keeper = &Keeper{Radio: b.radio, Post: func(f func()) { b.posted = append(b.posted, f) }}
	b.Fetch = func() (time.Duration, error) { b.asked++; return time.Hour, b.fail }
	b.Start()
	t.Cleanup(clock.Forget)
	return b
}

func (b *bench) settle() {
	for len(b.jobs)+len(b.posted) > 0 {
		for len(b.jobs) > 0 {
			(<-b.jobs)()
		}
		now := b.posted
		b.posted = nil
		for _, f := range now {
			f()
		}
	}
}

func (b *bench) wait(d time.Duration) {
	for ; d > 0; d -= time.Second {
		b.now = b.now.Add(time.Second)
		b.Tick(b.now)
		b.settle()
	}
}

func TestKeeper(t *testing.T) {
	b := start(t)
	b.wait(time.Minute)
	if b.radio.Status().State != Disconnected || b.Line() != "Not connected" {
		t.Error("joined nothing:", b.Line())
	}
	var got error
	b.Join("Living room", "wrong one", true, func(err error) { got = err })
	if b.Join("Garden shed", "password", true, func(err error) {
		if !errors.Is(err, ErrBusy) {
			t.Error("two at a time:", err)
		}
	}); !b.Busy() {
		t.Error("not busy")
	}
	b.settle()
	if !errors.Is(got, ErrPassword) || prefs.Now.SSID != "" {
		t.Error(got, prefs.Now)
	}
	b.Join("Living room", "password", true, func(err error) { got = err })
	b.settle()
	b.wait(2 * time.Second)
	if got != nil || b.Line() != "Living room" || !clock.Known() || b.asked != 1 {
		t.Error(got, b.Line(), clock.Known(), b.asked)
	}
	b.wait(5 * time.Hour)
	if b.asked != 1 {
		t.Error("asked", b.asked)
	}
	b.wait(2 * time.Hour)
	if b.asked != 2 {
		t.Error("asked", b.asked)
	}

	// The router goes away and comes back.
	b.radio.Away = true
	b.radio.Drop()
	b.wait(5 * time.Minute)
	if !strings.Contains(b.Line(), "out of reach") {
		t.Error(b.Line())
	}
	b.radio.Away = false
	b.wait(time.Minute)
	if b.Line() != "Living room" {
		t.Error(b.Line())
	}

	// A restart.
	keep.Flush()
	prefs.Now = prefs.Prefs{}
	prefs.Load()
	b.radio.set(Status{})
	b.wait(time.Minute)
	if b.Line() != "Living room" {
		t.Error("after a restart:", b.Line())
	}

	if err := b.Forget(); err != nil {
		t.Error(err)
	}
	b.settle()
	b.wait(time.Minute)
	prefs.Load()
	if prefs.Now.SSID != "" || prefs.Now.Password != "" || b.Line() != "Not connected" {
		t.Error("not forgotten:", prefs.Now, b.Line())
	}
}

func TestTimeServerFails(t *testing.T) {
	b := start(t)
	b.fail = errors.New("no answer")
	b.Join("Café Größe", "", false, func(error) {})
	b.settle()
	b.wait(10*time.Minute + 5*time.Second)
	if b.asked < 9 || b.asked > 11 || clock.Known() {
		t.Error("asked", b.asked)
	}
	if prefs.Now.SSID != "" {
		t.Error("remembered it anyway")
	}
}
