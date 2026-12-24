package ui

import (
	"strconv"
	"time"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"

	"tinyutils/look"
	"tinyutils/timer/timing"
)

type watchPage struct {
	timing.Stopwatch
	page  *Page
	time  readout
	laps  tw.ListView
	left  look.SoftButton // Lap or Reset
	right tw.FilledButton
}

func (p *watchPage) build(page *Page, t *tw.Theme) tw.Widget {
	p.page = page
	p.time.show(0, true)
	p.laps = tw.ListView{ItemBuilder: p.row, ItemExtent: t.Px(56), Separated: true}
	p.right.OnPressed = p.startOrStop
	p.refresh()
	return &tw.Column{Spacing: t.Px(8), Children: []tw.Widget{
		&tw.SizedBox{Height: t.Px(180), Child: &tw.Center{Child: &p.time}},
		&tw.Expanded{Child: &p.laps},
		&tw.Row{Spacing: t.Px(8), Children: []tw.Widget{
			&tw.Expanded{Child: &p.left}, &tw.Expanded{Child: &p.right},
		}},
	}}
}

func (p *watchPage) startOrStop() {
	if now := p.page.now(); p.Running() {
		p.Stop(now)
	} else {
		p.Start(now)
	}
	p.page.wake()
	p.refresh()
}

func (p *watchPage) lap() {
	p.Lap(p.page.now())
	p.refresh()
}

func (p *watchPage) reset() {
	p.Reset()
	p.page.wake()
	p.refresh()
}

// refresh follows a change of what the stopwatch does.
func (p *watchPage) refresh() {
	p.left.Label, p.left.OnPressed = "Lap", nil
	p.right.Label = "Start"
	switch {
	case p.Running():
		p.right.Label = "Stop"
		if p.Laps() < timing.MostLaps {
			p.left.OnPressed = p.lap
		}
	case p.Elapsed(time.Time{}) > 0:
		p.right.Label = "Resume"
		p.left.Label, p.left.OnPressed = "Reset", p.reset
	}
	p.left.MarkLayout()
	p.right.MarkLayout()
	if p.laps.ItemCount != p.Laps() {
		p.laps.ItemCount = p.Laps()
		p.laps.Refresh()
	}
}

// tick returns whether it has to be called again.
func (p *watchPage) tick(now time.Time) bool {
	p.time.show(p.Elapsed(now), true)
	return p.Running()
}

// row builds a row of the list, which has the last lap at the top.
func (p *watchPage) row(i int, old tw.Widget) tw.Widget {
	r, ok := old.(*lapRow)
	if !ok {
		r = &lapRow{}
	}
	lap := p.Laps() - 1 - i
	took, total := p.LapAt(lap)
	r.name = strconv.AppendInt(append(r.name[:0], "Lap "...), int64(lap+1), 10)
	r.took = timing.AppendHundredths(r.took[:0], took)
	r.total = timing.AppendHundredths(r.total[:0], total)
	return r
}

type lapRow struct {
	tw.Node
	name, took, total []byte
}

func (r *lapRow) Layout(c tw.Constraints) tw.Size { return tw.Size{W: c.MaxW, H: c.MaxH} }

func (r *lapRow) Paint(c *paint.Canvas) {
	t, w := r.Theme(), r.Size().W
	f, pad := t.Fonts[tw.BodyMedium], t.Px(20)
	y := (r.Size().H - f.Height()) / 2
	text(c, f, pad, y, r.name, t.Colors.OnSurfaceVariant)
	text(c, f, w*3/5-width(f, r.took), y, r.took, t.Colors.OnSurface)
	text(c, f, w-pad-width(f, r.total), y, r.total, t.Colors.OnSurfaceVariant)
}
