// title names fm's terminal after its folder. A window titles itself.
func (m *fm) title() {
	if m.t == nil {
		return
	}
	m.t.Write(fmt.Sprintf("\x1b]2;fm:%s\x07", m.cwd))
	m.t.Flush()
}
