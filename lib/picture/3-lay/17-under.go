// under is whether l has to turn below m.
func (l *link) under(m *link) bool {
	_, to := l.ends()
	from, _ := m.ends()
	return l != m && to == from
}
