// marks shows the marks (`sh/m`) as r marks does, a list to walk and to open
// from, by their path, for a folder may have a file of that name.
func (m *fm) marks() { m.show("read", "r", state.Path("marks", "")) }
