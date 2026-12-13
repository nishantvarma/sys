// reflow refills the prose the selection touches (format.Reflow):
// paragraphs in a note, comments in a program. It leaves the refilled
// lines selected, as > does, so = again says they are filled already, and
// one u undoes it.
func (e *editor) reflow() {
	a, c := e.rng()
	lo, hi, out, err := format.Reflow(e.b.path, e.b.strings(), a.line,
		c.line)
	switch {
	case err != nil:
		e.msg = err.Error()
		return
	case len(out) == 0:
		e.msg = "filled already"
		return
	}
	rows := make([][]rune, len(out))
	for i, l := range out {
		rows[i] = runes(l)
	}
	e.snapshot()
	e.b.replace(lo, hi, rows)
	e.selectLines(lo, lo+len(rows)-1)
}
