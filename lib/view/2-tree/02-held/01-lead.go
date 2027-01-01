// lead is a part's first part when it is a paragraph, which stands beside the
// part.
func lead(n *tree.Node) *tree.Node {
	if len(n.Kids) > 0 && n.Kids[0].Kind == "para" {
		return n.Kids[0]
	}
	return nil
}
