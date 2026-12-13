// mean makes what is selected this, at any prompt while ed runs, and once it
// is let go, the cursor's line. A move with nothing selected leaves cur alone,
// and so does a look with nothing moved, so that c plan.md at a prompt still
// means the whole file.
func (e *editor) mean() {
	moved := e.caret != e.picked
	e.picked = e.caret
	some := !e.caret.bare()
	if moved && (some || e.meant) {
		a, c := e.rng()
		e.this(a.line, c.line)
		e.meant = some
	}
}
