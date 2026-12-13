// revealAddr lands the cursor on path or path:line, keeping the line for
// the next edit. rg's path:line:text splits the same way. f's picks do not
// come here, for a bare path may hold a colon.
func (m *fm) revealAddr(addr string) {
	if addr == "" {
		return
	}
	p, rest, _ := strings.Cut(addr, ":")
	num, _, _ := strings.Cut(rest, ":")
	n, _ := strconv.Atoi(num)
	m.reveal(p, n)
}
