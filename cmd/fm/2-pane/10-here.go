// here is the cursor's row as an address, at a content hit's line, or "".
func (m *fm) here() string {
	c := m.cur()
	if n := m.hitLine(c); n > 0 {
		return outline.At(c, n)
	}
	return c
}
