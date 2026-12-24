package ui

import "tinyutils/beep"

// beeper is a signal for one app. They share the sound, which goes on until
// the last of them has stopped.
func (h *Home) beeper() *share { return &share{home: h} }

type share struct {
	home *Home
	on   bool
}

func (s *share) Start() { s.set(true) }
func (s *share) Stop()  { s.set(false) }

func (s *share) set(on bool) {
	if s.on == on {
		return
	}
	s.on = on
	h := s.home
	if on {
		if h.beeping++; h.beeping == 1 {
			h.beep.Start()
		}
	} else if h.beeping--; h.beeping == 0 {
		h.beep.Stop()
	}
}

// sound is a beep.Beeper, or a pretend one in a test.
type sound interface {
	Start()
	Stop()
}

var _ sound = (*beep.Beeper)(nil)
