// detach runs a terminal program on a terminal of its own, not fm's.
func (m *fm) detach(cmd ...string) {
	c := exec.Command("spawn", append([]string{"-t"}, cmd...)...)
	c.Dir = m.cwd
	outline.Start(c)
}
