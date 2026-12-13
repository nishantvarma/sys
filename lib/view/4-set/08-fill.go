// fill sets n's words filled to the view's width. The first line starts at
// column in; a mark, a row's name or an item's sign, comes first and the text
// follows from column hang, as do the later lines.
func (t *setter) fill(n *outline.Node, in, hang int, mark []piece, fg string,
	bold bool) {
	right := t.right()
	k := t.start(in)
	for _, p := range mark {
		t.put(k, p)
	}
	if len(mark) > 0 {
		if k.w > hang { // a mark too wide for its column
			k.add(" ", "", "", false)
		}
		k.pad(hang, "")
	}
	fresh, last := true, piece{}
	for _, w := range words(n, fg, bold) {
		wide := 0
		for _, p := range w {
			wide += tty.Width(p.text)
		}
		if !fresh && k.w+1+wide > right {
			t.end(k, n.ID)
			k, fresh = t.start(hang), true
		}
		// a space between two words of an address is the address's
		if !fresh {
			under := last.under && w[0].under
			t.put(k, piece{text: " ", fg: last.fg, under: under})
		}
		for _, p := range w {
			t.put(k, p)
		}
		fresh, last = false, w[len(w)-1]
	}
	t.end(k, n.ID)
}
