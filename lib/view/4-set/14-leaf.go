// leaf is a leaf of a part shown whole, set w wide as nroff sets a page. Each
// line's spot is the leaf, or a table's line. The lines are kept for a width
// till another tree is drawn (Draw).
func (v *Term) leaf(n *outline.Node, w int) []line {
	if v.leaves == nil || v.leavesW != w {
		v.leaves, v.leavesW = map[*outline.Node][]line{}, w
	}
	if ls, ok := v.leaves[n]; ok {
		return ls
	}
	in, t := margin+2*v.depth(n)+2, &setter{w: w}
	switch n.Kind {
	case "para":
		t.fill(n, in, in, nil, palette.Soft, false)
	case "code":
		t.code(n, in)
	case "table":
		t.table(n, in)
	case "row":
		said := lead(n)
		if said == nil {
			said = &outline.Node{ID: n.ID}
		}
		name := []Run{{Text: printable(n.Text), Color: palette.Fore}}
		col := column(v.up[n].Kids) + 2
		t.fill(said, in, in+col, name, palette.Soft, false)
	case "item", "step":
		s, c := sign(n)
		t.fill(n, in, in+tty.Width(s), []Run{{Text: s, Color: c}},
			palette.Fore, false)
	default:
		if written(n.Kind) {
			t.row(n, in, lookOf(n.Kind).Color)
			break
		}
		head := n.Kind == "title" || n.Kind == "section"
		t.fill(n, in, in, nil, lookOf(n.Kind).Color, head)
	}
	v.leaves[n] = t.out
	return t.out
}
