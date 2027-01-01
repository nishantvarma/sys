// answer does an ask (does), and replies what came of it on the connection it
// came by, which fr waits on (`cmd/fr/2-verbs/03-ask/01-ask.go`): at once to
// one that only asks, and to any other once all that it did is seen (draw), so
// what you type next goes where the eye went. Where windows are to close that
// is later (closes), but for a click on a sign, which has no terminal to say
// it on, so the bottom row does. An ask whose fr gave up and closed its
// connection is not done. Those that are there and back leave the eye where it
// was, or where it is once more as what had it is back.
func (s *host) answer(a *state.Asked, to net.Conn) {
	to.SetReadDeadline(time.Now().Add(time.Millisecond))
	if _, err := to.Read(make([]byte, 1)); !errors.Is(err,
		os.ErrDeadlineExceeded) {
		to.Close()
		return
	}
	had, ends := []*program{s.eye, s.lent}, len(s.endings)
	said, err := s.does(a)
	if slices.Contains([]string{"away", "full", "loose"}, a.Word) {
		for _, p := range had {
			if p != nil && s.seen(p) {
				s.give(p)
			}
		}
	}
	r := state.Reply{Said: said}
	if err != nil {
		r.Err = err.Error()
	}
	if slices.Contains([]string{"names", "read", "what"}, a.Word) {
		reply(to, r)
		return
	}
	if p := s.leads(a.Session); len(s.endings) > ends &&
		(p == nil || !p.due) {
		s.endings[ends].to = to
		return
	}
	s.replies = append(s.replies, func() { reply(to, r) })
}
