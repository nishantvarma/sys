// table reads a table's lines, the head first. The line of dashes is
// dropped, and with it markdown's alignment, for alignment is a look. A
// line and its cells have the line's address.
func table(ls []line, id string) *outline.Node {
	t := &outline.Node{ID: outline.At(id, ls[0].n), Kind: "table"}
	for i, l := range ls {
		if i == 1 {
			continue
		}
		at := outline.At(id, l.n)
		n := &outline.Node{ID: at, Kind: "line"}
		for _, c := range cells(l.text) {
			cell := &outline.Node{ID: at, Kind: "cell", Text: c}
			n.Kids = append(n.Kids, cell)
		}
		t.Kids = append(t.Kids, n)
	}
	return t
}
