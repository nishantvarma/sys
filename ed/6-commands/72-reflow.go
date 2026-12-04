// reflow refills the prose the selection touches, as its reader reads it
// (outline.Reflow): in a note its paragraphs, in a program its comments,
// filled to the measure, the lines its reader reads by as written. It
// leaves the lines it refilled selected, as > leaves its own, so that =
// again says they are filled already, and one u brings them back.
func (e *editor) reflow() {
	a, c := e.rng()
	lines := make([]string, e.b.rows())
	for i := range lines {
		lines[i] = string(e.b.line(i))
	}
	lo, hi, out, err := outline.Reflow(e.b.path, lines, a.line, c.line)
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
		rows[i] = []rune(l)
	}
	e.b.snapshot(e.caret)
	e.b.replace(lo, hi, rows)
	last := lo + len(rows) - 1
	e.caret.anchor = pos{lo, 0}
	e.caret.head = pos{last, e.b.lineLen(last)}
}
