// here is the cursor's row as an address, at a content hit's line.
func (m *fm) here() string {
	c := m.cur()
	if m.hit == c && m.line > 0 {
		return outline.At(c, m.line)
	}
	return c
}
