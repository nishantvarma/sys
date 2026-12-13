// keep writes the rows chosen, when they changed, as this window's file of
// them, these, an address a line, which any program may read and write
// (`sh/c:/marks, what m keeps/`).
func (m *fm) keep() {
	if now := text(m.chosen()); now != m.chose &&
		state.Put(m.path("these"), []byte(now)) == nil {
		m.kept, m.chose = now, now
	}
}
