// Place puts the cursor of tree n at at, as Cursor gives it, and takes it
// off every other node.
func Place(n *Node, at []int) {
	var off func(k *Node)
	off = func(k *Node) {
		k.Cur = false
		for _, c := range k.Kids {
			off(c)
		}
	}
	off(n)
	for _, i := range at {
		n = n.Kids[i]
	}
	n.Cur = len(at) > 0
}
