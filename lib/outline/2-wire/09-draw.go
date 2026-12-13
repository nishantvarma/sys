func (s *stream) Draw(n *Node, status string, state []string) {
	d := draw{Tree: n, Status: status, State: state}
	if n != nil && n == s.last {
		d.Tree, d.Cur = nil, Cursor(n)
	}
	s.last = n
	s.out.Encode(msg{Draw: &d})
}
