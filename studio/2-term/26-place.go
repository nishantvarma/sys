// place is the tab in a slot's place, of its tabs tps, by its place
// among them: of those the frame's window shows together, the one asked
// from, else the one with the eye, else the first; -1 with none there,
// the panel hidden. It is the one a word means by the tab shown, as in
// gio's window (`gio/5-host/31-put.go`).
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
