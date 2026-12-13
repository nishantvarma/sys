// room is what text put over the selection takes the place of: whole lines, or
// as c does, all but the space at its ends (inner). An end where text brings a
// space of its own gives up the one there. In insert it is all of it, as in a
// plain editor.
func (e *editor) room(text []rune) (pos, pos) {
	a, c := e.rng()
	if e.mode == insert || e.whole() {
		return a, c
	}
	in, out := e.inner()
	if tty.Class(text[0]) != tty.Blank {
		a = in
	}
	if tty.Class(text[len(text)-1]) != tty.Blank {
		c = out
	}
	return a, c
}
