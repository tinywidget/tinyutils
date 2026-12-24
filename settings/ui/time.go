package ui

import (
	"strconv"
	"time"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint/icons"

	"tinyutils/clock"
	"tinyutils/look"
	"tinyutils/prefs"
)

func date(t time.Time) string {
	return t.Weekday().String()[:3] + " " + strconv.Itoa(t.Day()) + " " + t.Month().String()[:3] + " " + strconv.Itoa(t.Year())
}

// zoneRow is a row of the list of time zones.
type zoneRow struct {
	tw.ListTile
	index int
}

func (p *Page) zonePage() tw.Widget {
	list := &tw.ListView{ItemCount: len(clock.Zones)}
	list.ItemBuilder = func(i int, old tw.Widget) tw.Widget {
		chosen := i == clock.ZoneIndex()
		r, ok := old.(*zoneRow)
		if !ok || (r.Trailing != nil) != chosen { // children must stay the same
			r = &zoneRow{}
			if chosen {
				r.Trailing = &tw.Icon{Icon: icons.Check}
			}
			r.OnTap = func() {
				clock.SetZone(r.index)
				prefs.Now.Zone = clock.Zones[r.index].Name
				prefs.Save()
				p.refresh()
				p.App().Pop()
			}
		}
		z := &clock.Zones[i]
		r.index, r.Title, r.Subtitle = i, z.Name, zoneLine(z)
		return r
	}
	return &tw.Scaffold{AppBar: &tw.AppBar{Title: "Time zone"}, Body: list}
}

// zoneLine is such as "UTC-7, with summer time".
func zoneLine(z *clock.Zone) string {
	s, m := "UTC", z.Standard
	if m < 0 {
		s, m = s+"–", -m
	} else {
		s += "+"
	}
	s += strconv.Itoa(m / 60)
	if m%60 != 0 {
		s += ":" + strconv.Itoa(m%60)
	}
	if z.Summer != clock.Never {
		s += ", with summer time"
	}
	return s
}

const firstYear = 2026

// timePage sets the clock by hand.
func (p *Page) timePage() tw.Widget {
	now, ok := clock.Now()
	if !ok || now.Year() < firstYear {
		now = time.Date(firstYear, 1, 1, 12, 0, 0, 0, time.UTC)
	}
	hour, minute := look.HourWheel(prefs.Now.TwelveHour), &look.Wheel{Count: 60}
	day := &look.Wheel{Count: 31, Text: func(n int) string { return strconv.Itoa(n + 1) }}
	month := &look.Wheel{Count: 12, Text: func(n int) string { return time.Month(n + 1).String()[:3] }}
	year := &look.Wheel{Count: 50, Text: func(n int) string { return strconv.Itoa(firstYear + n) }}
	hour.Set(now.Hour())
	minute.Set(now.Minute())
	day.Set(now.Day() - 1)
	month.Set(int(now.Month()) - 1)
	year.Set(min(now.Year()-firstYear, year.Count-1))

	set := func() {
		y, m, d := firstYear+year.Value(), time.Month(month.Value()+1), day.Value()+1
		t := time.Date(y, m, d, hour.Value(), minute.Value(), 0, 0, time.UTC)
		if t.Day() != d {
			p.App().ShowSnackBar(m.String() + " doesn't have " + strconv.Itoa(d) + " days")
			return
		}
		clock.SetLocal(t)
		p.refresh()
		p.App().Pop()
	}
	return &tw.Scaffold{AppBar: &tw.AppBar{Title: "Set the time"}, Body: &tw.Builder{Builder: func(t *tw.Theme) tw.Widget {
		row := func(wheels ...tw.Widget) tw.Widget {
			r := &tw.Row{Spacing: t.Px(8)}
			for _, w := range wheels {
				r.Children = append(r.Children, &tw.Expanded{Child: w})
			}
			return r
		}
		return &tw.Padding{Padding: tw.Symmetric(t.Px(12), t.Px(4)), Child: &tw.Column{
			MainAxisAlignment: tw.MainAxisSpaceBetween, CrossAxisAlignment: tw.CrossAxisStretch,
			Children: []tw.Widget{row(hour, minute), row(day, month, year), &tw.FilledButton{Label: "Set", OnPressed: set}},
		}}
	}}}
}
