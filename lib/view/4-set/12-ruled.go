func (t *setter) ruled(cols []int, in int, id string) {
	k := t.start(in)
	for j, w := range cols {
		if j > 0 {
			k.add("  ", "", "", false)
		}
		if j == len(cols)-1 {
			w = min(w, t.right()-k.w)
		}
		k.add(strings.Repeat("─", max(0, w)), palette.Quiet, "", false)
	}
	t.end(k, id)
}
