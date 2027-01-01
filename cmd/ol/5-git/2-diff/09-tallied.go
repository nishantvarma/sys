// tallied ends the text of part n of a diff's tree, and of each part under it,
// with what it holds added and removed (changes).
func tallied(n *tree.Node) {
	every([]*tree.Node{n}, func(k *tree.Node) {
		if c := changes(k); c != "" {
			k.Text += "  " + c
		}
	})
}
