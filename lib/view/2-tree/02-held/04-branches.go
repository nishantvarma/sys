// branches is what a part shows unfolded: what it holds whole, but its
// paragraphs.
func branches(n *tree.Node) []*tree.Node {
	return slices.DeleteFunc(slices.Clone(holds(n)),
		func(k *tree.Node) bool { return k.Kind == "para" })
}
