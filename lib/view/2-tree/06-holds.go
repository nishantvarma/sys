// holds is what a part shows whole. A row's lead stands beside its name, and a
// table sets its own lines.
func holds(n *outline.Node) []*outline.Node {
	switch n.Kind {
	case "row":
		return held(n)
	case "table":
		return nil
	}
	return n.Kids
}
