// Draw says what changed since the last draw: of the same tree its cursor, of
// a text its lines (Stand), and after a Wake that changed nothing, nothing.
func (s *stream) Draw(n *Node, status string, state []string) {
	last, d := s.last, Draw{Tree: n, Status: status, State: state}
	if s.woken && n != last.Tree && reflect.DeepEqual(d, last) {
		return
	}
	s.last = d
	if n != nil && n == last.Tree {
		d.Tree, d.Cur = nil, Cursor(n)
	} else if d.Head, d.Tail = Stand(last.Tree, n); d.Head+d.Tail > 0 {
		some := *n
		some.Kids = n.Kids[d.Head : len(n.Kids)-d.Tail]
		d.Tree = &some
	}
	s.out.Encode(Msg{Draw: &d})
}
