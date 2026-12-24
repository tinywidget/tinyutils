//go:build diag

package ui

var tourAt int

// Tour opens the apps one after another, three times, for run's test on the board. It
// returns what it did, or "" at the end.
func (h *Home) Tour() string {
	if h.open != nil {
		h.App().Pop()
		return "back"
	}
	if tourAt < 3*len(h.tiles) {
		t := h.tiles[tourAt%len(h.tiles)]
		tourAt++
		h.show(t)
		return t.name
	}
	return ""
}
