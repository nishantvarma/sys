// pipe is |: the selection, or with none the cursor's line, goes through a
// command of the shell (through), and what that prints takes its place and is
// left selected. The space at its ends stays, as c leaves it (inner), but
// lines go whole. A command that fails changes nothing, and ed says why. ed
// waits for it, and has its name on the bottom line meanwhile.
func (e *editor) pipe() {
	line, ok := e.prompt("| ")
	if !ok || strings.TrimSpace(line) == "" {
		return
	}
	a, c := e.inner()
	if e.caret.bare() || e.whole() {
		a, c = pos{a.line, 0}, lineEnd(e.b, c)
	}
	in := raw(e.b.text(a, c))
	e.msg = "| " + line
	e.draw()
	e.msg = ""
	out, err := through(line, in)
	switch {
	case err != nil:
		e.msg = err.Error()
	case out == in:
		e.msg = "no change"
	case out == "":
		e.snapshot()
		e.b.cut(a, c)
		e.place(a)
	default:
		e.snapshot()
		end := e.b.over(a, c, runes(out))
		e.caret = taken(a, back(e.b, end))
	}
}
