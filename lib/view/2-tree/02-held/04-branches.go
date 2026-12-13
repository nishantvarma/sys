// branches is what a part shows unfolded: what it holds whole, but its
// paragraphs.
func branches(n *outline.Node) []*outline.Node {
	return slices.DeleteFunc(slices.Clone(holds(n)),
		func(k *outline.Node) bool { return k.Kind == "para" })
}
