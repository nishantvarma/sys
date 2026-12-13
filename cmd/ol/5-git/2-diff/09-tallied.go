// tallied ends the text of part n of a diff's tree, and of each part under it,
// with what it holds added and removed, +3 −1, and returns those counts. A
// part that holds no line added or removed says nothing: an empty file, one
// named alone, or one changed only in its mode.
func tallied(n *outline.Node) (add, del int) {
	for _, k := range n.Kids {
		switch k.Kind {
		case "add":
			add++
		case "del":
			del++
		case "same", "meta":
		default:
			a, d := tallied(k)
			add, del = add+a, del+d
		}
	}
	if add+del > 0 {
		n.Text += fmt.Sprintf("  +%d −%d", add, del)
	}
	return add, del
}
