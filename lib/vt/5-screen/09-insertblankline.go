// insertblankline inserts n blank lines at the cursor's, in the scroll
// region, st's tinsertblankline.
func (t *Term) insertblankline(n int) {
	if t.c.y >= t.top && t.c.y <= t.bot {
		t.scrolldown(t.c.y, n)
	}
}
