// marked is the id of the row mark put the cursor on among ns, and theirs; ""
// for none.
func marked(ns []*outline.Node) string {
	for _, n := range ns {
		if n.Cur {
			return n.ID
		}
		if id := marked(n.Kids); id != "" {
			return id
		}
	}
	return ""
}
