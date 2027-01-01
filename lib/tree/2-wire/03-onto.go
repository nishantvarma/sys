// Onto is the whole tree that d draws over last, the tree drawn before it.
func (d *Draw) Onto(last *Node) *Node {
	if d.Tree == nil {
		Place(last, d.Cur)
		return last
	}
	Keep(d.Tree, last, d.Head, d.Tail)
	return d.Tree
}
