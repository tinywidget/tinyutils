// Package ui is the page with the settings for all apps.
package ui

import (
	"time"

	tw "github.com/tinywidget/tinywidget"

	"tinyutils/clock"
	"tinyutils/look"
	"tinyutils/prefs"
	"tinyutils/wifi"
)

// Page is the whole app.
type Page struct {
	tw.Scaffold
	dark, day24        *tw.Value[bool]
	wireless, zone, at tw.ListTile
	wifi               *wifiPage // while it is open
	frames             look.Frames
	minute             time.Time // that is shown
}

// New builds the app.
func New() *Page {
	p := &Page{dark: tw.NewValue(false), day24: tw.NewValue(!prefs.Now.TwelveHour)}
	p.frames.Each = p.tick

	p.wireless = tw.ListTile{Title: "Wi-Fi", OnTap: func() {
		if wifi.Board.Radio == nil {
			p.App().ShowSnackBar("Wi-Fi doesn't work on this board yet")
			return
		}
		p.App().Push(p.newWifiPage())
	}}
	p.zone = tw.ListTile{Title: "Time zone", OnTap: func() { p.App().Push(p.zonePage()) }}
	p.at = tw.ListTile{Title: "Time", OnTap: func() { p.App().Push(p.timePage()) }}

	p.Body = &tw.Builder{Builder: func(t *tw.Theme) tw.Widget {
		return &tw.Column{CrossAxisAlignment: tw.CrossAxisStretch, Children: []tw.Widget{
			&tw.Padding{Padding: tw.All(t.Px(4)), Child: &tw.Row{Children: []tw.Widget{
				&look.BackButton{},
				&tw.SizedBox{Width: t.Px(12)},
				&tw.Expanded{Child: &tw.Text{Data: "Settings", Style: tw.TitleLarge}},
				// As high as in the other apps, also without a BackButton.
				&tw.SizedBox{Height: t.ButtonHeight},
			}}},
			&tw.Expanded{Child: &tw.SingleChildScrollView{Child: &tw.Column{
				CrossAxisAlignment: tw.CrossAxisStretch, MainAxisSize: tw.MainAxisMin,
				Children: []tw.Widget{
					switchTile("Dark theme", p.dark, func(on bool) { look.SetDark(p.App(), on) }),
					&tw.Divider{},
					&p.wireless,
					&tw.Divider{},
					&p.zone,
					&p.at,
					switchTile("24-hour clock", p.day24, func(on bool) {
						prefs.Now.TwelveHour = !on
						prefs.Save()
						p.refresh()
					}),
				},
			}}},
		}}
	}}
	return p
}

// switchTile is a row that turns something on or off, wherever one taps it.
func switchTile(title string, v *tw.Value[bool], changed func(bool)) tw.Widget {
	return &tw.ListTile{
		Title: title, Trailing: &tw.Switch{Value: v, OnChanged: changed},
		OnTap: func() { v.Set(!v.Get()); changed(v.Get()) },
	}
}

func (p *Page) Mount() {
	p.dark.Set(look.IsDark(p.App().Theme()))
	p.day24.Set(!prefs.Now.TwelveHour)
	wifi.Board.Changed = p.refresh
	p.refresh()
	p.frames.Start(p.App())
}

func (p *Page) Unmount() { wifi.Board.Changed = nil }

// tick keeps the time right while the page is there.
func (p *Page) tick(time.Time) bool {
	if p.App() == nil {
		return false
	}
	if t, ok := clock.Now(); ok && !t.Truncate(time.Minute).Equal(p.minute) {
		p.refresh()
	}
	return true
}

// refresh shows what has changed.
func (p *Page) refresh() {
	subtitle(&p.wireless, wifi.Board.Line())
	name := "Not chosen yet"
	if i := clock.ZoneIndex(); i >= 0 {
		name = clock.Zones[i].Name
	}
	subtitle(&p.zone, name)
	t, ok := clock.Now()
	p.minute = t.Truncate(time.Minute)
	switch {
	case ok && clock.ZoneIndex() < 0:
		subtitle(&p.at, string(clock.Append(nil, t, prefs.Now.TwelveHour))+" in UTC. Choose your zone")
	case ok:
		subtitle(&p.at, string(clock.Append(nil, t, prefs.Now.TwelveHour))+", "+date(t))
	case wifi.Board.Radio != nil:
		subtitle(&p.at, "Comes with Wi-Fi, or set it here")
	default:
		subtitle(&p.at, "Not set yet")
	}
	if p.wifi != nil {
		p.wifi.showStatus()
	}
}

func subtitle(t *tw.ListTile, s string) {
	if t.Subtitle != s {
		t.Subtitle = s
		t.MarkPaint()
	}
}

// Icon draws two sliders, the app's icon for the launcher.
func Icon(p *look.Pen) {
	for i, x := range [...]float32{21, 11, 18} {
		y := float32(7 + 9*i)
		p.Line(2.5, 4, y, 28, y)
		p.Erase = true
		p.Dot(x, y, 5.5)
		p.Erase = false
		p.Dot(x, y, 3.8)
	}
}
