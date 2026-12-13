// travel goes to the last state in from and returns its caret, or is false
// where there is none. The state it leaves goes in to, with c, the live caret,
// so the way back puts the cursor where the edit left it.
func (b *buffer) travel(from, to *[]snap, c sel) (sel, bool) {
	last := len(*from) - 1
	if last < 0 {
		return c, false
	}
	s := (*from)[last]
	*from = (*from)[:last]
	*to = append(*to, snap{b.lines, c})
	b.lines = s.lines
	b.dirty = sha256.Sum256(b.bytes()) != b.disk
	return s.caret, true
}
