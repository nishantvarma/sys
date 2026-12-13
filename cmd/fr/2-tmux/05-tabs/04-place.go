// place is the index of the tab in a slot's place: of those the window
// shows, the one asked from, else the one with the eye, else the first; -1
// if none is shown. A word means this tab by "the one shown", as in gio's
// window (`cmd/gio/5-host/11-tabs/07-put.go`).
func place(tps []tabPane, win, from string) int {
	first, eyed := -1, -1
	for i, tp := range tps {
		switch {
		case tp.window != win:
		case tp.pane == from:
			return i
		case tp.eye:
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
