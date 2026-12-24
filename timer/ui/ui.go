// Package ui is the page with the timer and the stopwatch.
package ui

import (
	"time"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"

	"tinyutils/look"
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

	ticker  func() // tick; kept, because making it takes memory
	ticking bool   // it will be called in the next frame
}

// New builds the app.
func New(signals ...Signal) *Page {
	p := &Page{onTimer: tw.NewValue(true), onWatch: tw.NewValue(false)}
	p.ticker = p.tick
	p.signals = append(signals, &p.alarm)
	p.alarm.shown, p.alarm.onTap = tw.NewValue(false), p.stopAlarm
	p.tabs = look.Choice{
		Labels: [2]string{"Timer", "Stopwatch"},
		Icons:  [2]*paint.Icon{hourglassIcon, stopwatchIcon},
		OnChanged: func() {
			p.onTimer.Set(p.tabs.Chosen == 0)
			p.onWatch.Set(p.tabs.Chosen == 1)
		},
	}
	p.Body = &tw.Builder{Builder: func(t *tw.Theme) tw.Widget {
		return &tw.Stack{Children: []tw.Widget{
			&tw.Padding{
				Padding: tw.EdgeInsets{Left: t.Px(12), Top: t.Px(8), Right: t.Px(12), Bottom: t.Px(12)},
				Child: &tw.Column{Spacing: t.Px(8), Children: []tw.Widget{
					&tw.Row{Spacing: t.Px(4), Children: []tw.Widget{
						&tw.Expanded{Child: &p.tabs}, look.ThemeButton(),
					}},
					&tw.Expanded{Child: &tw.Stack{Children: []tw.Widget{
						&tw.Visibility{Visible: p.onTimer, Child: p.timer.build(p, t)},
						&tw.Visibility{Visible: p.onWatch, Child: p.watch.build(p, t)},
					}}},
				}},
			},
			&tw.Visibility{Visible: p.alarm.shown, Child: &p.alarm},
		}}
	}}
	return p
}

func (p *Page) now() time.Time { return p.App().Clock() }

// wake makes sure that tick runs in the next frame.
func (p *Page) wake() {
	if !p.ticking {
		p.ticking = true
		p.App().Post(p.ticker)
	}
}

// tick shows what time it is. It runs in every frame while something moves,
// also on the tab that can't be seen, and not at all otherwise.
func (p *Page) tick() {
	p.ticking = false
	now := p.now()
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
	if timer || watch || ended {
		p.wake()
	}
}

func (p *Page) stopAlarm() {
	p.ringing = false
	for _, s := range p.signals {
		s.Stop()
	}
	p.timer.cancel()
}
