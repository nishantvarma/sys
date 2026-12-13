// spot is the place a key on a line names: the line by its node's id, as
// draw names it, and the rune the key gives, or else the line's start. It
// is false for a line of another file.
func (e *editor) spot(id string, at int) (pos, bool) {
	path, n := outline.Address(id)
	if n < 1 || path != e.where() {
		return pos{}, false
	}
	return pos{n - 1, max(0, at-1)}, true
}
