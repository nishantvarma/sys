func (s *stream) Draw(n *Node, status string, state []string) {
	d := draw{Tree: n, Status: status, State: state}
	if n != nil && n == s.last {
		d.Tree, d.Cur = nil, Cursor(n)
	} else if d.Head, d.Tail = Stand(s.last, n); d.Head+d.Tail > 0 {
		some := *n
		some.Kids = n.Kids[d.Head : len(n.Kids)-d.Tail]
		d.Tree = &some
	}
	s.last = n
	s.out.Encode(msg{Draw: &d})
}
