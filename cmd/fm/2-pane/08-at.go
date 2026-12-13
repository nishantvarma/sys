func (m *fm) at(name string) int {
	return slices.IndexFunc(m.files, func(f entry) bool {
		return f.name == name
	})
}
