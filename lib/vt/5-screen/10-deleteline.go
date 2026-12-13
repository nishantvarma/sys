// deleteline deletes n lines at the cursor's, in the scroll region, st's
// tdeleteline.
func (t *Term) deleteline(n int) {
	if t.c.y >= t.top && t.c.y <= t.bot {
		t.scrollup(t.c.y, n, false)
	}
}
