// Write is what the program wrote, put on the screen in order, st's
// ttyread and twrite: a rune cut by the end of p waits for the rest,
// which the next Write brings. It never fails.
func (t *Term) Write(p []byte) (int, error) {
	n := len(p)
	if t.cut != nil {
		p = append(t.cut, p...)
	}
	k := t.write(p, false)
	t.cut = nil
	if k < len(p) {
		t.cut = append([]byte(nil), p[k:]...)
	}
	return n, nil
}
