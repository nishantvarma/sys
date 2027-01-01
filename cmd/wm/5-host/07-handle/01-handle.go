// handle does one piece of news on the window's thread. It returns what a
// program copied, and whether the window is done.
func (s *host) handle(e news) (copied *tree.Clip, done bool) {
	if e.out != nil || e.m != nil {
		s.said(e.p)
	}
	switch {
	case e.ask != nil:
		s.answer(e.ask, e.to)
	case e.selected != nil:
		e.selected.cur = state.Read(state.Path("cur", "none"))
	case e.out != nil:
		s.printed(e.p, e.out)
	case e.ended:
		return nil, s.died(e.p)
	case e.m == nil:
		s.follow()
	case e.m.Draw != nil:
		s.drew(e.p, e.m.Draw)
	case e.m.Ask != nil:
		ask := e.m.Ask
		e.p.ask(ask.Prompt, ask.Def, e.p.answered)
		e.p.asking, e.p.one = !ask.Key, ask.Key
		e.p.acting = false
	case e.m.Copy != nil:
		return e.m.Copy, false
	}
	return nil, false
}
