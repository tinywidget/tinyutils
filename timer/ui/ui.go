// Package ui is the page with the timer and the stopwatch.
package ui

import (
	"time"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"

	"tinyutils/look"
	"tinyutils/timer/timing"
)

// Signal gets someone's attention when the timer has ended. The page always
// flashes; New takes others, such as a sound.
type Signal interface {
	Start()
	Stop() // someone tapped the screen
}

// Page is the whole app.
type Page struct {
	tw.Scaffold
	tabs             look.Choice
	onTimer, onWatch *tw.Value[bool]
	timer            timerPage
	watch            watchPage
	alarm            alarm
	signals          []Signal
	ringing          bool

	app    *tw.App // also while another page is shown
	frames look.Frames
}

// New builds the app.
func New(signals ...Signal) *Page {
	p := &Page{onTimer: tw.NewValue(true), onWatch: tw.NewValue(false)}
	p.frames.Each = p.tick
	p.signals = append(signals, &p.alarm)
	p.alarm.page = p
	p.tabs = look.Choice{
		Labels: [2]string{"Timer", "Stopwatch"},
		Icons:  [2]*paint.Icon{hourglassIcon, stopwatchIcon},
		OnChanged: func() {
			p.onTimer.Set(p.tabs.Chosen == 0)
			p.onWatch.Set(p.tabs.Chosen == 1)
		},
	}
	p.Body = &tw.Builder{Builder: func(t *tw.Theme) tw.Widget {
		return &tw.Padding{
			Padding: tw.EdgeInsets{Left: t.Px(12), Top: t.Px(8), Right: t.Px(12), Bottom: t.Px(12)},
			Child: &tw.Column{Spacing: t.Px(8), Children: []tw.Widget{
				&tw.Row{Spacing: t.Px(4), Children: []tw.Widget{
					&look.BackButton{}, &tw.Expanded{Child: &p.tabs}, &look.ThemeButton{},
				}},
				&tw.Expanded{Child: &tw.Stack{Children: []tw.Widget{
					&tw.Visibility{Visible: p.onTimer, Child: p.timer.build(p, t)},
					&tw.Visibility{Visible: p.onWatch, Child: p.watch.build(p, t)},
				}}},
			}},
		}
	}}
	return p
}

func (p *Page) Mount() { p.app = p.App() }

func (p *Page) now() time.Time { return p.app.Clock() }

func (p *Page) wake() { p.frames.Start(p.app) }

// tick shows what time it is. It runs in every frame while something moves,
// also when another tab or another page is shown, and not at all otherwise.
func (p *Page) tick(now time.Time) bool {
	timer, watch := p.timer.tick(now), p.watch.tick(now)
	ended := p.timer.Ended(now)
	if ended {
		p.alarm.show(p.timer.Since(now))
		if !p.ringing {
			p.ringing = true
			for _, s := range p.signals {
				s.Start()
			}
		}
	}
	return timer || watch || ended
}

func (p *Page) stopAlarm() {
	p.ringing = false
	for _, s := range p.signals {
		s.Stop()
	}
	p.timer.cancel()
}

// StartTimer begins a timer without a finger.
func (p *Page) StartTimer(d time.Duration) {
	p.timer.Start(p.now(), d)
	p.timer.refresh()
}

// Ringing reports whether the timer has ended and nobody has tapped yet.
func (p *Page) Ringing() bool { return p.ringing }

// Idle reports whether nothing is lost if the page goes and is made again.
func (p *Page) Idle() bool {
	return !p.ringing && !p.timer.Set() && !p.watch.Running() && p.watch.Elapsed(time.Time{}) == 0
}

// Status adds a line about what is going on to to, for the launcher.
func (p *Page) Status(to []byte) []byte {
	if p.app == nil {
		return to
	}
	now := p.now()
	switch {
	case p.timer.Running(now):
		return append(timing.Append(to, p.timer.Left(now)+time.Second-1), " left"...)
	case p.timer.Paused():
		return append(timing.Append(to, p.timer.Left(now)+time.Second-1), " paused"...)
	case p.watch.Running():
		return timing.Append(to, p.watch.Elapsed(now))
	}
	return to
}
