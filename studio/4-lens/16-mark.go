// mark puts the cursor on row, the one a move put it on, while the tree
// holds it; else on the part at the line at, where the cursor is (here),
// or on the nearest above it, as ed's cursor is in the part it is in: of
// the parts in that file, the one starting last at or above the line, the
// deepest of those that start on it, whatever order the reader put them
// in, as Go's puts a method under its type; with none, the view puts the
// cursor on the first. It takes the cursor off any part it was on, for a
// tree is marked again as the cursor moves.
func mark(n *outline.Node, at, row string) {
	path, line := outline.Address(at)
	var cur, moved *outline.Node
	best := 0
	var walk func(ns []*outline.Node)
	walk = func(ns []*outline.Node) {
		for _, k := range ns {
			k.Cur = false
			if k.ID == row {
				moved = k
			}
			if p, l := outline.Address(k.ID); p == path && l > 0 &&
				l <= line && l >= best {
				cur, best = k, l
			}
			walk(k.Kids)
		}
	}
	walk(n.Kids)
	if moved != nil {
		cur = moved
	}
	if cur != nil {
		cur.Cur = true
	}
}
