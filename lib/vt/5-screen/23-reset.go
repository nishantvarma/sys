// reset brings the terminal back to its first state, st's treset: the
// cursor home in the terminal's colours, a tab stop each tabspaces, the
// whole screen the scroll region, the sets the USA's, wrap and UTF-8
// on, and both screens blank.
func (t *Term) reset() {
	t.c = cursor{attr: Cell{Fg: Fore, Bg: Back}}
	for x := range t.tabs {
		t.tabs[x] = x > 0 && x%tabspaces == 0
	}
	t.top, t.bot = 0, t.rows-1
	t.mode = t.mode&^termmodes | modewrap | modeutf8
	t.trantbl = [4]charset{}
	t.charset = 0
	for range 2 {
		t.moveto(0, 0)
		t.savecursor()
		t.clearregion(0, 0, t.cols-1, t.rows-1)
		t.swapscreen()
	}
}
