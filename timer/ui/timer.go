package ui

import (
	"strconv"
	"time"

	tw "github.com/tinywidget/tinywidget"

	"tinyutils/look"
	"tinyutils/timer/timing"
)

// presets are in minutes.
var presets = [...]int{1, 3, 5, 10, 15, 30}

// timerPage has two faces: wheels to set the time, and a ring that shows how
// much is left.
type timerPage struct {
	timing.Timer
	page              *Page
	setting, counting *tw.Value[bool]
	wheels            [3]look.Wheel // hours, minutes, seconds
	start             tw.FilledButton
	ring              ring
	left              readout
	note              *tw.Value[string]
	pause             tw.FilledButton
}

func (p *timerPage) build(page *Page, t *tw.Theme) tw.Widget {
	p.page = page
	p.setting, p.counting, p.note = tw.NewValue(true), tw.NewValue(false), tw.NewValue("")
	p.start.Label = "Start"
	p.pause.OnPressed = p.pauseOrResume

	wheels := &tw.Row{Spacing: t.Px(8)}
	for i, label := range []string{"hours", "minutes", "seconds"} {
		w := &p.wheels[i]
		w.Count, w.Changed = 60, p.wheelTurned
		wheels.Children = append(wheels.Children, &tw.Expanded{Child: &tw.Column{
			MainAxisSize: tw.MainAxisMin,
			Children:     []tw.Widget{&tw.Text{Data: label, Style: tw.BodySmall}, w},
		}})
	}
	p.wheels[0].Count = 24
	p.wheels[0].Set(int(last / time.Hour))
	p.wheels[1].Set(int(last / time.Minute % 60))
	p.wheels[2].Set(int(last / time.Second % 60))
	p.wheelTurned()

	set := &tw.Column{MainAxisAlignment: tw.MainAxisSpaceEvenly, Children: []tw.Widget{wheels}}
	const columns = 3
	chips := &tw.Column{MainAxisSize: tw.MainAxisMin, Spacing: t.Px(8)}
	for i := 0; i < len(presets); i += columns {
		row := &tw.Row{Spacing: t.Px(8)}
		for _, m := range presets[i : i+columns] {
			row.Children = append(row.Children, &tw.Expanded{Child: p.preset(m)})
		}
		chips.Children = append(chips.Children, row)
	}
	set.Children = append(set.Children, chips, &tw.Row{Children: []tw.Widget{&tw.Expanded{Child: &p.start}}})

	p.ring.Child = &tw.Column{MainAxisSize: tw.MainAxisMin, Children: []tw.Widget{
		&p.left, &tw.Text{Value: p.note},
	}}
	count := &tw.Column{Children: []tw.Widget{
		&tw.Expanded{Child: &p.ring},
		&tw.Row{Spacing: t.Px(8), Children: []tw.Widget{
			&tw.Expanded{Child: look.NewSoftButton("Cancel", p.cancel)}, &tw.Expanded{Child: &p.pause},
		}},
	}}
	return &tw.Stack{Children: []tw.Widget{
		&tw.Visibility{Visible: p.setting, Child: set},
		&tw.Visibility{Visible: p.counting, Child: count},
	}}
}

func (p *timerPage) preset(minutes int) tw.Widget {
	return look.NewSoftButton(strconv.Itoa(minutes)+" min", func() {
		now := p.page.now()
		p.wheels[0].TurnTo(0, now)
		p.wheels[1].TurnTo(minutes, now)
		p.wheels[2].TurnTo(0, now)
	})
}

// chosen is what the wheels say.
func (p *timerPage) chosen() time.Duration {
	h, m, s := p.wheels[0].Value(), p.wheels[1].Value(), p.wheels[2].Value()
	return time.Duration(h*3600+m*60+s) * time.Second
}

// wheelTurned turns the Start button off for 0:00:00.
func (p *timerPage) wheelTurned() {
	if off := p.chosen() == 0; off != (p.start.OnPressed == nil) {
		p.start.OnPressed = nil
		if !off {
			p.start.OnPressed = p.begin
		}
		p.start.MarkPaint()
	}
}

// last is what the wheels start with: the last time that was used.
var last = 5 * time.Minute

func (p *timerPage) begin() {
	last = p.chosen()
	p.page.StartTimer(last)
}

func (p *timerPage) pauseOrResume() {
	if now := p.page.now(); p.Paused() {
		p.Resume(now)
	} else {
		p.Pause(now)
	}
	p.refresh()
}

func (p *timerPage) cancel() {
	p.Cancel()
	p.refresh()
}

// refresh follows a change of what the timer does.
func (p *timerPage) refresh() {
	if p.Set() {
		p.pause.Label = "Pause"
		p.note.Set("of " + string(timing.Append(nil, p.Length())))
		if p.Paused() {
			p.pause.Label = "Resume"
			p.note.Set("Paused")
		}
		p.pause.MarkLayout()
	}
	p.left.dim(p.Paused())
	p.ring.dim(p.Paused())
	p.setting.Set(!p.Set())
	p.counting.Set(p.Set())
	p.page.wake()
}

// tick returns whether it has to be called again.
func (p *timerPage) tick(now time.Time) bool {
	if p.Set() {
		// Rounded up, so that it is 0:00 at the end and not a second before.
		left := p.Left(now)
		p.left.show(left+time.Second-1, false)
		p.ring.show(float32(left) / float32(p.Length()))
	}
	return p.Running(now)
}
