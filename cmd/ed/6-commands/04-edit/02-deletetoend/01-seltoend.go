// selToEnd selects through the line's last rune, not to lineEnd, the line
// break: cut would take the break too and join the next line on. It
// returns false on an empty line.
func (e *editor) selToEnd() bool {
	if e.b.lineLen(e.head().line) == 0 {
		return false
	}
	e.selectWith(func(b *buffer, p pos) pos {
		return pos{p.line, b.lineLen(p.line) - 1}
	})
	return true
}
