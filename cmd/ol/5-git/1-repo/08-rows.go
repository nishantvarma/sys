// rows are the commits' nodes.
func rows(cs []commit) (ns []*tree.Node) {
	for _, c := range cs {
		ns = append(ns, c.n)
	}
	return ns
}
