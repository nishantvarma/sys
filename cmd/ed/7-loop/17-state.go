// state is what ed says of itself on the status line: its mode, and what else
// is so, with how many lines are selected where it is more than one.
func (e *editor) state() []string {
	t := []string{e.mode.name()}
	if e.ext {
		t[0] = "extend"
	}
	if e.recording {
		t = append(t, "recording")
	}
	if e.b.dirty {
		t = append(t, "+")
	}
	if e.b.bound {
		t = append(t, "read-only")
	}
	if e.held {
		t = append(t, "held")
	}
	a, c := e.rng()
	if n := c.line - a.line + 1; n > 1 {
		t = append(t, fmt.Sprintf("%d lines", n))
	}
	return t
}
