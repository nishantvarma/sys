// selToEnd selects through the line's last rune, not to lineEnd, the line
// break: cut would take the break too and join the next line on. It
// returns false when no rune is left to take: on an empty line, or with the
// head on the break, as x leaves it.
func (e *editor) selToEnd() bool {
	h := e.head()
	n := e.b.lineLen(h.line)
	if n == 0 || !e.ext && h.col >= n {
		return false
	}
	e.span(h, pos{h.line, n - 1})
	return true
}
