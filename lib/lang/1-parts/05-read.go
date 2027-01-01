func read(ls []line, id string) []*tree.Node {
	ps := parts(ls, id)
	spans(ps)
	return ps
}
