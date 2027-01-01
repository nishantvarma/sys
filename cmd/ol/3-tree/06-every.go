// every does do to each part in ns and all it holds, a part before its own.
func every(ns []*tree.Node, do func(n *tree.Node)) {
	for _, n := range ns {
		do(n)
		every(n.Kids, do)
	}
}
