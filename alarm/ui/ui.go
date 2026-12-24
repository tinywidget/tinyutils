// Package ui is the page of the alarm clock.
package ui

import (
	"strconv"
	"time"

	tw "github.com/tinywidget/tinywidget"

	"tinyutils/alarm/alarms"
	"tinyutils/clock"
	"tinyutils/keep"
	"tinyutils/look"
	"tinyutils/prefs"
)

// Signal gets someone's attention. The page always flashes; New takes others,
// such as a sound.
type Signal interface {
	Start()
	Stop()
}

const (
	snoozeTime = 5 * time.Minute
	// After this long, nobody is there, and only the screen goes on.
	soundTime = 10 * time.Minute
)

// Page is the whole app.
type Page struct {
	tw.Scaffold
	set       alarms.Set
	time      *tw.Value[string]
	next      *tw.Value[string]
	list      tw.ListView
	signals   []Signal
	ring      ring
	snoozed   bool
	snoozeEnd time.Time // by the app's clock, which never jumps
	app       *tw.App   // also while another page is shown
	frames    look.Frames
	shown     time.Time // the minute on the page
	week      *week     // of the last page that changed an alarm
}

// New builds the app.
func New(signals ...Signal) *Page {
	p := &Page{time: tw.NewValue(""), next: tw.NewValue(""), signals: signals}
	p.set.Decode(keep.Load(keep.Alarms))
	p.set.Sort()
	p.frames.Each = p.tick
	p.ring.page = p
	p.list.ItemBuilder = p.row
	p.Body = &tw.Builder{Builder: func(t *tw.Theme) tw.Widget {
		return &tw.Column{CrossAxisAlignment: tw.CrossAxisStretch, Children: []tw.Widget{
			&tw.Padding{Padding: tw.All(t.Px(4)), Child: &tw.Row{Children: []tw.Widget{
				&look.BackButton{}, &tw.Spacer{}, &look.ThemeButton{},
			}}},
			&tw.Text{Value: p.time, Style: tw.DisplayLarge, TextAlign: tw.AlignCenter},
			&tw.Padding{Padding: tw.Symmetric(t.Px(16), t.Px(8)), Child: &tw.Text{Value: p.next, TextAlign: tw.AlignCenter}},
			&tw.Divider{},
			&tw.Expanded{Child: &p.list},
			&tw.Padding{Padding: tw.All(t.Px(12)), Child: &tw.FilledButton{Label: "Add an alarm", OnPressed: p.add}},
		}}
	}}
	return p
}

// Start lets the alarms ring from now on, also if the page was never opened.
func (p *Page) Start(app *tw.App) {
	p.app = app
	p.wake()
}

func (p *Page) Mount() {
	p.app = p.App()
	p.shown = time.Time{}
	p.refresh()
}

func (p *Page) wake() { p.frames.Start(p.app) }

// tick runs in every frame while there is something to wait for.
func (p *Page) tick(now time.Time) bool {
	wall, known := clock.Now()
	if known {
		if at, due := p.set.Due(wall, clock.Changes); due {
			p.save() // one that rings once is off now
			p.start(now, at)
		}
	}
	if p.snoozed && !now.Before(p.snoozeEnd) {
		p.start(now, wall)
	}
	if p.ring.up {
		p.ring.tick(now)
	}
	if p.App() != nil && !wall.Truncate(time.Minute).Equal(p.shown) {
		p.show()
	}
	_, any := p.set.Next(wall)
	return any || p.snoozed || p.ring.up || p.App() != nil
}

// refresh follows a change of the alarms.
func (p *Page) refresh() {
	p.list.ItemCount = len(p.set.Alarms)
	if p.App() != nil {
		p.list.Refresh()
		p.show()
	}
	p.wake()
}

func (p *Page) changed() {
	p.set.Sort()
	p.save()
	p.refresh()
}

func (p *Page) save() { keep.Later(keep.Alarms, p.set.Encode) }

// show puts the time on the page, and which alarm is next.
func (p *Page) show() {
	wall, known := clock.Now()
	p.shown = wall.Truncate(time.Minute)
	if !known {
		p.time.Set("--:--")
		p.next.Set("Alarms can't ring yet: the time isn't known. Join Wi-Fi or set the clock in Settings.")
		return
	}
	p.time.Set(hourMinute(wall))
	next, ok := p.set.Next(wall)
	switch {
	case p.snoozed:
		p.next.Set("Rings again at " + hourMinute(wall.Add(p.snoozeEnd.Sub(p.app.Clock()))))
	case clock.ZoneIndex() < 0:
		p.next.Set("This is UTC. Choose your time zone in Settings.")
	case !ok:
		p.next.Set("No alarm is on")
	default:
		p.next.Set("Next: " + when(next, wall) + ", in " + until(next.Sub(p.shown)))
	}
}

func hourMinute(t time.Time) string { return string(clock.Append(nil, t, prefs.Now.TwelveHour)) }

// when is such as "tomorrow at 07:00".
func when(t, now time.Time) string {
	day := func(t time.Time) time.Time { return t.Truncate(24 * time.Hour) }
	switch day(t).Sub(day(now)) / (24 * time.Hour) {
	case 0:
		return "today at " + hourMinute(t)
	case 1:
		return "tomorrow at " + hourMinute(t)
	}
	return t.Weekday().String() + " at " + hourMinute(t)
}

func until(d time.Duration) string {
	m := int(d / time.Minute)
	switch days, h := m/(24*60), m/60; {
	case days > 1:
		return strconv.Itoa(days) + " days"
	case h > 0:
		return strconv.Itoa(h) + " h " + strconv.Itoa(m%60) + " min"
	}
	return strconv.Itoa(m) + " min"
}

// days says when an alarm rings.
func days(mask uint8) string {
	switch mask {
	case 0:
		return "Once"
	case 127:
		return "Every day"
	case 0b0111110:
		return "Monday to Friday"
	case 0b1000001:
		return "Saturday and Sunday"
	}
	s := ""
	for i := range 7 {
		if d := time.Weekday((i + 1) % 7); mask>>d&1 == 1 {
			if s != "" {
				s += ", "
			}
			s += d.String()[:3]
		}
	}
	return s
}

// row is an alarm in the list.
type row struct {
	tw.ListTile
	index int
	on    *tw.Value[bool]
}

func (p *Page) row(i int, old tw.Widget) tw.Widget {
	r, ok := old.(*row)
	if !ok {
		r = &row{on: tw.NewValue(false)}
		r.Trailing = &tw.Switch{Value: r.on, OnChanged: func(on bool) {
			p.set.Alarms[r.index].On = on
			p.changed()
		}}
		r.OnTap = func() { p.edit(r.index) }
	}
	a := &p.set.Alarms[i]
	r.index = i
	r.Title = hourMinute(time.Date(2026, 1, 1, a.Hour, a.Minute, 0, 0, time.UTC))
	r.Subtitle = days(a.Days)
	r.on.Set(a.On)
	return r
}

func (p *Page) add() {
	if len(p.set.Alarms) == alarms.Max {
		p.App().ShowSnackBar("There is room for " + strconv.Itoa(alarms.Max) + " alarms. Change one of them")
		return
	}
	p.edit(-1)
}

// start shows the alarm. at is the time that it was set for.
func (p *Page) start(now, at time.Time) {
	p.snoozed = false
	if p.ring.up {
		return
	}
	p.ring.start(now, hourMinute(at))
	for _, s := range p.signals {
		s.Start()
	}
}

// stop ends it, for good or for a while.
func (p *Page) stop(snooze bool) {
	for _, s := range p.signals {
		s.Stop()
	}
	if snooze {
		p.snoozed, p.snoozeEnd = true, p.app.Clock().Add(snoozeTime)
	}
	p.refresh()
}

// Ringing reports whether an alarm rings.
func (p *Page) Ringing() bool { return p.ring.up }

// Status adds the time of the next alarm to to, for the launcher.
func (p *Page) Status(to []byte) []byte {
	wall, known := clock.Now()
	if next, ok := p.set.Next(wall); known && ok {
		return clock.Append(to, next, prefs.Now.TwelveHour)
	}
	return to
}

// Icon draws an alarm clock, the app's icon for the launcher.
func Icon(p *look.Pen) {
	p.Line(5, 6.5, 8.5, 9.5, 5.5)
	p.Line(5, 25.5, 8.5, 22.5, 5.5)
	p.Line(3, 9, 26, 7, 28.5)
	p.Line(3, 23, 26, 25, 28.5)
	p.Erase = true
	p.Dot(16, 17.5, 12.5)
	p.Erase = false
	p.Dot(16, 17.5, 11)
	p.Erase = true
	p.Dot(16, 17.5, 8.2)
	p.Erase = false
	p.Line(2.4, 16, 12, 16, 17.5, 20, 20)
}
