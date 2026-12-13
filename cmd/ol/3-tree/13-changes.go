// changes is what a part of a diff's tree holds added and removed, +3 −1; ""
// where it holds no line of either: an empty file, one named alone, or one
// changed only in its mode.
func changes(n *outline.Node) string {
	add, del := 0, 0
	every(n.Kids, func(k *outline.Node) {
		switch k.Kind {
		case "add":
			add++
		case "del":
			del++
		}
	})
	if add+del == 0 {
		return ""
	}
	return fmt.Sprintf("+%d −%d", add, del)
}
