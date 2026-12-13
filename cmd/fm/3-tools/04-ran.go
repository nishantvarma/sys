// ran runs a command that shows nothing, and is whether it did its work; where
// it did not, the foot says why.
func (m *fm) ran(name string, args ...string) bool {
	c := exec.Command(name, args...)
	c.Dir = m.cwd
	out, err := c.CombinedOutput()
	if err != nil {
		m.flash(name + " failed: " + cmp.Or(
			strings.TrimSpace(string(out)), err.Error()))
	}
	return err == nil
}
