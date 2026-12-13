// send is enter, r this | p %panel: this is the selection, or with none the
// cursor's line and what is indented under it (prompt.Block), and it goes to
// the terminal in the panel, by fr hand
// (`cmd/fr/3-verbs/10-hand/02-handed.go`). A program started by t % runs it,
// and a shell waits for Return. The cursor goes on to the next line that has
// text, so enter again sends what follows, and this stays what was sent. A
// blank line sends nothing.
func (e *editor) send() {
	a, c := e.rng()
	if e.caret.bare() {
		var lines []string
		for i := range e.b.rows() {
			lines = append(lines, string(e.b.line(i)))
		}
		last := prompt.Block(lines, a.line)
		a, c = pos{a.line, 0}, pos{last, e.b.lineLen(last)}
	}
	text := string(e.b.text(a, c))
	if strings.TrimSpace(text) != "" {
		e.this(a.line, c.line)
		h := exec.Command("fr", "hand", text)
		h.Env = append(os.Environ(), "FR="+e.slot)
		if out, err := h.CombinedOutput(); err != nil {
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
