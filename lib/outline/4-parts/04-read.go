func read(ls []line, id string) []*Node {
	ps := parts(ls, id)
	spans(ps)
	return ps
}
