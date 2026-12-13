func read(ls []line, id string) []*outline.Node {
	ps := parts(ls, id)
	spans(ps)
	return ps
}
