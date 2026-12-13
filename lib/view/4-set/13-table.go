// table sets a table in columns, each as wide as its widest cell and two
// spaces from the next, as column -t does (`doc/rule/layout/padding`); the
// head is bold, with a quiet rule under. Where the view is too narrow a line's
// last cell is filled and hung at its column; what is wider is cut.
func (t *setter) table(n *outline.Node, in int) {
	var cols []int
	for _, l := range n.Kids {
		for j, c := range l.Kids {
			if j == len(cols) {
				cols = append(cols, 0)
			}
			cols[j] = max(cols[j], phrase(c, false).w)
		}
	}
	for i, l := range n.Kids {
		head, hang, last := i == 0, in, &outline.Node{ID: l.ID}
		mark := &ink{} // the cells but the last, in their columns
		for j, c := range l.Kids {
			if j == len(l.Kids)-1 {
				last = c
				break
			}
			hang += cols[j] + 2
			mark.put(phrase(c, head).runs...).pad(hang-in, "")
		}
		t.fill(last, in, hang, mark.runs, palette.Fore, head)
		if head {
			t.ruled(cols, in, l.ID)
		}
	}
}
