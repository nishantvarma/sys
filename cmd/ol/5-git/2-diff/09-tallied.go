// tallied ends the text of part n of a diff's tree, and of each part under it,
// with what it holds added and removed (changes).
func tallied(n *outline.Node) {
	every([]*outline.Node{n}, func(k *outline.Node) {
		if c := changes(k); c != "" {
			k.Text += "  " + c
		}
	})
}
