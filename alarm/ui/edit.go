package ui

import (
	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"

	"tinyutils/alarm/alarms"
	"tinyutils/clock"
	"tinyutils/look"
	"tinyutils/prefs"
)

// edit opens the page that changes alarm i, or adds one for -1.
func (p *Page) edit(i int) {
	a, title := alarms.Alarm{Hour: 7}, "New alarm"
	var actions []tw.Widget
	if i >= 0 {
		a, title = p.set.Alarms[i], "Change alarm"
		actions = []tw.Widget{&tw.TextButton{Label: "Delete", OnPressed: func() {
			p.set.Alarms = append(p.set.Alarms[:i], p.set.Alarms[i+1:]...)
			p.changed()
			p.App().Pop()
		}}}
	}
	hour, minute := look.HourWheel(prefs.Now.TwelveHour), &look.Wheel{Count: 60}
	hour.Set(a.Hour)
	minute.Set(a.Minute)
	on := &week{mask: a.Days, text: tw.NewValue(days(a.Days))}
	p.week = on
	save := func() {
		a := alarms.Alarm{Hour: hour.Value(), Minute: minute.Value(), Days: on.mask, On: true}
		if i < 0 {
			p.set.Alarms = append(p.set.Alarms, a)
		} else {
			p.set.Alarms[i] = a
		}
		p.changed()
		p.App().Pop()
		if wall, ok := clock.Now(); ok {
			next := a.Next(wall)
			p.App().ShowSnackBar("Rings " + when(next, wall))
		}
	}
	p.App().Push(&tw.Scaffold{
		AppBar: &tw.AppBar{Title: title, Actions: actions},
		Body: &tw.Builder{Builder: func(t *tw.Theme) tw.Widget {
			return &tw.Padding{Padding: tw.All(t.Px(12)), Child: &tw.Column{
				MainAxisAlignment: tw.MainAxisSpaceBetween, CrossAxisAlignment: tw.CrossAxisStretch,
				Children: []tw.Widget{
					&tw.Row{Spacing: t.Px(8), Children: []tw.Widget{&tw.Expanded{Child: hour}, &tw.Expanded{Child: minute}}},
					&tw.Column{MainAxisSize: tw.MainAxisMin, CrossAxisAlignment: tw.CrossAxisStretch, Spacing: t.Px(8), Children: []tw.Widget{
						on, &tw.Text{Value: on.text, TextAlign: tw.AlignCenter},
					}},
					&tw.FilledButton{Label: "Save", OnPressed: save},
				},
			}}
		}},
	})
}

// week is a row of seven days to turn on and off, Monday first.
type week struct {
	tw.Node
	mask uint8
	text *tw.Value[string]
	down int // the day under the finger, plus 1
}

func (w *week) Layout(c tw.Constraints) tw.Size {
	return tw.Size{W: c.MaxW, H: c.MaxW / 7}
}

func (w *week) Pointer(e tw.PointerEvent) {
	s := w.Size()
	at := 0
	if e.X >= 0 && e.X < s.W && e.Y >= 0 && e.Y < s.H {
		at = e.X*7/s.W + 1
	}
	switch e.Kind {
	case tw.PointerDown:
		w.down = at
	case tw.PointerUp:
		if at == w.down && at > 0 {
			w.mask ^= 1 << (at % 7) // Sunday, the last one, is day 0
			w.text.Set(days(w.mask))
			w.MarkPaint()
		}
	}
}

func (w *week) Paint(c *paint.Canvas) {
	t, s := w.Theme(), w.Size()
	f, col := t.Fonts[tw.LabelLarge], &t.Colors
	size := s.H - t.Px(10)
	for i := range 7 {
		label := "MTWTFSS"[i : i+1]
		x := i * s.W / 7
		back, front := col.SurfaceContainer, col.OnSurfaceVariant
		if w.mask>>((i+1)%7)&1 == 1 {
			back, front = col.Primary, col.OnPrimary
		}
		c.RRect(paint.XYWH(x+(s.W/7-size)/2, (s.H-size)/2, size, size), size/2, back)
		c.Text(f, x+(s.W/7-f.Width(label))/2, (s.H-f.Height())/2, label, front)
	}
}
