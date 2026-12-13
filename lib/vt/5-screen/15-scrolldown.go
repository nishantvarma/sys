// scrolldown moves the lines from orig to the scroll region's bottom
// down by n, n blank ones coming in at orig, st's tscrolldown.
func (t *Term) scrolldown(orig, n int) {
	n = limit(n, 0, t.bot-orig+1)
	t.clearregion(0, t.bot-n+1, t.cols-1, t.bot)
	for i := t.bot; i >= orig+n; i-- {
		t.lines[i], t.lines[i-n] = t.lines[i-n], t.lines[i]
	}
}
