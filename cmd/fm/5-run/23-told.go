// told does a verb said of a row: of that row alone, whatever is chosen, which
// stays so.
func (m *fm) told(b *binding, ev outline.Key) {
	sel := m.sel
	if ev.Node != "" {
		m.sel = map[string]bool{}
	}
	m.text = ev.Text
	b.act()
	m.text = ""
	if ev.Node != "" {
		m.sel = sel
	}
}
