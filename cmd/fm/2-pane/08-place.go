// place is where fm is: the row under the cursor, else the folder. It is
// what ' pins and what Tab goes back to.
func (m *fm) place() string {
	if c := m.cur(); c != "" {
		return c
	}
	return m.cwd
}
