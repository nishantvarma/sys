// create is t: a file, or with a slash after its name a folder, by the word
// itself (`sh/t`), which writes over nothing.
func (m *fm) create() {
	name := m.ask("create: ", "")
	if name != "" && m.ran("t", name) {
		m.ls()
		m.land(filepath.Base(name))
	}
}
