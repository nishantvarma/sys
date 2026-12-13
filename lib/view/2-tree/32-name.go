// name is a part's first line as a row shows it; a table's, its head's cells.
func name(n *outline.Node) string {
	if n.Kind == "table" && len(n.Kids) > 0 {
		var head []string
		for _, c := range n.Kids[0].Kids {
			head = append(head, c.Text)
		}
		return printable(strings.Join(head, "  "))
	}
	first, _, _ := strings.Cut(n.Text, "\n")
	return printable(first)
}
