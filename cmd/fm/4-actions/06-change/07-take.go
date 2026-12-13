// take moves paths into gone (`sh/take`), and is whether it did.
func (m *fm) take(paths ...string) bool {
	return m.ran("take", paths...)
}
