// fill sets n's words filled to the view's width. The first line starts at
// column in; a mark, a row's name or an item's sign, comes first and the text
// follows from column hang, as do the later lines.
func (t *setter) fill(n *outline.Node, in, hang int, mark []Run, fg string,
	bold bool) {
	k := t.start(in).put(mark...)
	if len(mark) > 0 {
		if k.w > hang { // a mark too wide for its column
			k.add(" ", "", "", false)
		}
		k.pad(hang, "")
	}
	fresh, last := true, Run{}
	for _, word := range words(n, fg, bold) {
		if !fresh && k.w+1+word.w > t.right() {
			t.end(k, n.ID)
			k, fresh = t.start(hang), true
		}
		// a space between two words of an address is the address's
		if !fresh {
			k.put(Run{Text: " ", Color: last.Color,
				Under: last.Under && word.runs[0].Under})
		}
		k.put(word.runs...)
		fresh, last = false, word.runs[len(word.runs)-1]
	}
	t.end(k, n.ID)
}
