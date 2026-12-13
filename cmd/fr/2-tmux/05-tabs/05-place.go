// place is the index of the tab in a slot's place: of those in sight, the one
// asked from, else the one with the eye, else the first; -1 if none is in
// sight. A word means this tab by "the one shown", as in sys's window
// (`cmd/window/5-host/10-tabs/07-put.go`).
func place(tps []tabPane, from string) int {
	first, eyed := -1, -1
	for i, tp := range tps {
		switch {
		case !tp.Sight:
		case tp.pane == from:
			return i
		case tp.Eye:
			eyed = i
		case first < 0:
			first = i
		}
	}
	if eyed >= 0 {
		return eyed
	}
	return first
}
