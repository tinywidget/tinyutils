package clock

import (
	"encoding/binary"
	"testing"
	"time"
	_ "time/tzdata"
)

// TestZones compares every hour of some years with Go's own list.
func TestZones(t *testing.T) {
	official := map[string][]string{
		"Honolulu": {"Pacific/Honolulu"}, "Anchorage": {"America/Anchorage"}, "Los Angeles": {"America/Los_Angeles"},
		"Phoenix": {"America/Phoenix"}, "Denver": {"America/Denver"}, "Mexico City": {"America/Mexico_City"},
		"Chicago": {"America/Chicago"}, "Bogota": {"America/Bogota"}, "New York": {"America/New_York"},
		"Halifax": {"America/Halifax"}, "St. John's": {"America/St_Johns"}, "São Paulo": {"America/Sao_Paulo"},
		"UTC": {"UTC"}, "London": {"Europe/London"}, "Lagos": {"Africa/Lagos"}, "Berlin, Paris": {"Europe/Berlin", "Europe/Paris"},
		"Johannesburg": {"Africa/Johannesburg"}, "Athens, Helsinki": {"Europe/Athens", "Europe/Helsinki"},
		"Istanbul, Nairobi": {"Europe/Istanbul", "Africa/Nairobi"}, "Dubai": {"Asia/Dubai"}, "Karachi": {"Asia/Karachi"},
		"India": {"Asia/Kolkata"}, "Kathmandu": {"Asia/Kathmandu"}, "Dhaka": {"Asia/Dhaka"},
		"Bangkok, Jakarta": {"Asia/Bangkok", "Asia/Jakarta"}, "China, Singapore": {"Asia/Shanghai", "Asia/Singapore"},
		"Perth": {"Australia/Perth"}, "Tokyo, Seoul": {"Asia/Tokyo", "Asia/Seoul"}, "Adelaide": {"Australia/Adelaide"},
		"Brisbane": {"Australia/Brisbane"}, "Sydney": {"Australia/Sydney"}, "Auckland": {"Pacific/Auckland"},
	}
	for i := range Zones {
		z := &Zones[i]
		if i > 0 && z.Standard < Zones[i-1].Standard {
			t.Error(z.Name, "is out of order")
		}
		if len(official[z.Name]) == 0 {
			t.Error("nothing to compare with:", z.Name)
		}
		for _, name := range official[z.Name] {
			loc, err := time.LoadLocation(name)
			if err != nil {
				t.Fatal(err)
			}
			for at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC); at.Year() < 2032; at = at.Add(30 * time.Minute) {
				if _, want := at.In(loc).Zone(); z.Offset(at)*60 != want {
					t.Errorf("%s at %v: %d, not %d", name, at, z.Offset(at)*60, want)
					break
				}
			}
		}
	}
}

func TestSet(t *testing.T) {
	now := time.Unix(1000, 0)
	Mono = func() time.Time { return now }
	defer func() { Mono = time.Now; Forget(); SetZone(-1) }()
	if _, ok := Now(); ok {
		t.Error("known from nowhere")
	}
	SetZone(ZoneNamed("Denver"))
	for _, s := range []string{"2026-12-23T21:30:00Z", "2026-07-04T00:10:00Z", "2026-03-08T03:00:00Z", "2026-11-01T02:30:00Z"} {
		wall, _ := time.Parse(time.RFC3339, s)
		SetLocal(wall)
		if got, ok := Now(); !ok || !got.Equal(wall) {
			t.Errorf("%v, not %v", got, wall)
		}
		now = now.Add(time.Hour)
		if got, _ := Now(); !got.Equal(wall.Add(time.Hour)) {
			t.Errorf("an hour later: %v", got)
		}
	}
}

func TestAppend(t *testing.T) {
	for at, want := range map[int][2]string{0: {"00:00", "12:00 AM"}, 545: {"09:05", "9:05 AM"}, 720: {"12:00", "12:00 PM"}, 1439: {"23:59", "11:59 PM"}} {
		m := time.Date(2026, 1, 1, 0, at, 0, 0, time.UTC)
		if a, b := string(Append(nil, m, false)), string(Append(nil, m, true)); a != want[0] || b != want[1] {
			t.Errorf("%q, %q; want %q", a, b, want)
		}
	}
}

func TestAnswer(t *testing.T) {
	sent := time.Unix(50, 0)
	got := sent.Add(200 * time.Millisecond)
	for _, want := range []time.Time{time.Date(2026, 12, 23, 21, 0, 0, 5e8, time.UTC), time.Date(2036, 3, 1, 0, 0, 0, 0, time.UTC)} {
		p := make([]byte, 48)
		p[0], p[1] = 4<<3|4, 2
		binary.BigEndian.PutUint64(p[24:], 77)
		binary.BigEndian.PutUint32(p[40:], uint32(want.Unix()+2208988800))
		binary.BigEndian.PutUint32(p[44:], uint32(want.Nanosecond()/1000*4295))
		by, err := answer(p, 77, sent, got)
		if d := got.Add(by).Sub(want.Add(100 * time.Millisecond)); err != nil || d.Abs() > time.Millisecond {
			t.Errorf("%v: off by %v, %v", want, d, err)
		}
		if _, err := answer(p, 78, sent, got); err == nil {
			t.Error("took the answer to another question")
		}
		if _, err := answer(p[:40], 77, sent, got); err == nil {
			t.Error("took a short answer")
		}
	}
}
