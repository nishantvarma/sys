// send is enter: this, the selection, or with none the cursor's line and what
// is indented under it (prompt.Block), goes to the terminal that had your keys
// last, by fr hand (`cmd/wm/6-mouse/08-handed.go`). A program started by
// t % runs it, and a shell waits for Return. The cursor goes on to the next
// line that has text, so enter again sends what follows, and this stays what
// was sent. A blank line sends nothing.
func (e *editor) send() {
	a, c := e.rng()
	if e.caret.bare() {
		last := prompt.Block(e.b.strings(), a.line)
		a, c = pos{a.line, 0}, pos{last, e.b.lineLen(last)}
	}
	text := string(e.b.text(a, c))
	if strings.TrimSpace(text) != "" {
		e.this(a.line, c.line)
		out, err := state.Fr(e.name, "hand", text).CombinedOutput()
		if err != nil {
			e.msg = strings.TrimSpace(string(out))
			return
		}
	}
	next := c.line + 1
	for next < e.b.last() && e.b.lineLen(next) == 0 {
		next++
	}
	e.place(pos{min(next, e.b.last()), 0})
	e.picked, e.meant = e.caret, false
}
