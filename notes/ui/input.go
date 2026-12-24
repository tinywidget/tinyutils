package ui

import (
	"strconv"
	"unicode/utf8"

	tw "github.com/tinywidget/tinywidget"
)

const (
	// The longest name of a list and the longest line, in characters.
	maxName, maxLine = 40, 300

	tight = 400 // bytes; with less than this left, the pages say so
	most  = 4   // bytes that a character can need

	full = "The memory is full. Delete something to add more."
)

// input is a text field that takes no more than there is memory for. So
// whatever is in it can be saved.
type input struct {
	tw.TextField
	room    func() int // for all of its text, in bytes
	longest int        // in characters
	meter   *meter
	changed func(text string) // may be nil
}

func (f *input) prepare(label, text string) {
	f.Label, f.TextCapitalization = label, tw.CapitalizeSentences
	f.Controller = &tw.TextEditingController{}
	f.Controller.SetText(text)
	f.OnChanged = func(text string) {
		if f.changed != nil {
			f.changed(text)
		}
		f.limit()
	}
	f.limit()
}

// limit works out how much more can be typed.
func (f *input) limit() {
	text := f.Controller.Text()
	left, n := f.room()-len(text), utf8.RuneCountInString(text)
	f.MaxLength = min(n+max(left, 0)/most, f.longest)
	// 0 would be no limit at all. If even one character is too much, the book
	// refuses it, and it stays in the field.
	f.MaxLength = max(f.MaxLength, 1)
	f.meter.show(left, n >= f.longest)
}

// meter is a line that says how much memory is left, once that gets tight.
type meter struct {
	tw.Text
	alarm bool
}

// show is given how many bytes are left, and whether the text can't get any
// longer anyway.
func (m *meter) show(left int, longest bool) {
	s := ""
	switch {
	case longest:
		s = "It can't be longer than this."
	case left < most:
		s = full
	case left < tight:
		s = "Room for " + strconv.Itoa(left) + " more characters"
	}
	if s != m.Data {
		m.Data, m.alarm = s, longest || left < most
		m.MarkLayout()
	}
}

func (m *meter) Layout(c tw.Constraints) tw.Size {
	if m.Data == "" {
		return tw.Size{}
	}
	m.Style, m.Color = tw.BodySmall, m.Theme().Colors.OnSurfaceVariant
	if m.alarm {
		m.Color = m.Theme().Colors.Error
	}
	return m.Text.Layout(c)
}
