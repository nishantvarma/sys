// Draw shows the tree, the program's word and its state. Another tree starts
// at its top, with an outline's parts unfolded and whole. A draw behind the
// view's own moves keeps the cursor where they went, and the folds made since
// (behind).
func (v *Term) Draw(n *outline.Node, status string, state []string) {
	if v.last == nil || n.ID != v.last.ID {
		v.top, v.moved = 0, nil
		v.folded, v.whole = map[string]bool{}, map[string]bool{}
	}
	if n != v.last { // drawn again, its leaves stand as they were set
		v.leaves = nil
	}
	v.last, v.status, v.state = n, status, state
	v.index()
	c := v.marked()
	v.behind(c)
	if v.isOutline() && c != nil && v.cur == "" {
		v.reveal(c)
	}
	v.show(status)
}
