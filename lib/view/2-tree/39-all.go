// all is the act of L and H, every part at once, as l and h do one: L
// shows every part whole, as the outline starts, and H folds every part
// that holds parts, the cursor going to the part it is in that shows. It
// says the row the cursor goes to; moved is false when it stays.
func all(whole bool) func(v *Term, _ string) (string, bool) {
	return func(v *Term, _ string) (string, bool) {
		if whole {
			clear(v.folded)
			clear(v.whole)
			return "", false
		}
		c := v.cursor(v.rows())
		var walk func(n *outline.Node)
		walk = func(n *outline.Node) {
			if len(holds(n)) == 0 {
				return
			}
			if n != v.last && len(branches(n)) > 0 {
				v.folded[n.ID] = true
			}
			v.whole[n.ID] = false
			for _, k := range holds(n) {
				walk(k)
			}
		}
		walk(v.last)
		if c == nil {
			return "", false
		}
		rows, r := v.rows(), v.rowOf(c)
		for r != nil && r != v.last && !slices.Contains(rows, r) {
			r = v.up[r]
		}
		if r == nil || r == v.last || r == c {
			return "", false
		}
		return r.ID, true
	}
}
