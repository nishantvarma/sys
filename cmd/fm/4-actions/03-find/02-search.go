// search lands on a line found by its text, which s says as path:line:text.
// What find picks is not cut so, for a bare path may hold a colon.
func (m *fm) search() {
	pat := m.ask("rg: ", "")
	if pat == "" {
		return
	}
	if hit := m.pick("s", pat); hit != "" {
		p, rest, _ := strings.Cut(hit, ":")
		line, _, _ := strings.Cut(rest, ":")
		n, _ := strconv.Atoi(line)
		m.reveal(p, n)
	}
}
