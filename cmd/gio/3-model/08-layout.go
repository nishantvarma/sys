func (a *app) layout() {
	a.rows, a.cur = nil, 0
	if a.tree == nil {
		return
	}
	if !a.isText() {
		a.v.Draw(a.tree, a.status, a.state)
		return
	}
	a.rows = a.tree.Kids
	for i, k := range a.rows {
		for _, r := range k.Runs { // a line holds the cursor in a run
			if r.Cur {
				a.cur = i
			}
		}
	}
}
