// bookmark says the row with c and records it with m, as a select, so
// that m offers it later: fm writes cur on every row, but records only
// here. A content hit keeps its line, as ed's save does.
func (m *fm) bookmark() {
	c := m.cur()
	if c == "" {
		return
	}
	if n := m.hitLine(c); n > 0 {
		c += ":" + strconv.Itoa(n)
	}
	cmd := exec.Command("c", c)
	cmd.Dir = m.cwd
	if cmd.Start() == nil {
		go func() { // reaped, or a zombie stays per press
			if cmd.Wait() == nil {
				exec.Command("m", "-v", "c").Run()
			}
		}()
		m.flash("bookmarked " + filepath.Base(c))
	}
}
