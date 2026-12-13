// scrollup moves the lines from orig to the scroll region's bottom up
// by n, n blank ones coming in at the bottom, st's tscrollup; with
// tohist, as a newline and IND ask, those leaving the main screen's top
// are kept first (keep), as st's scrollback patch keeps them.
func (t *Term) scrollup(orig, n int, tohist bool) {
	n = limit(n, 0, t.bot-orig+1)
	if tohist && orig == 0 && t.mode&modealtscreen == 0 {
		for _, line := range t.lines[:n] {
			t.keep(line)
		}
	}
	t.clearregion(0, orig, t.cols-1, orig+n-1)
	for i := orig; i <= t.bot-n; i++ {
		t.lines[i], t.lines[i+n] = t.lines[i+n], t.lines[i]
	}
}
