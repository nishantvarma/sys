// died takes the end of a program, and says whether the window ends with it.
// The program stays as it last looked, but for its cursor (settle), and one
// that drew nothing by what it said. But a terminal of yours takes its line
// with it, and one that a click started, and that said nothing, is forgotten.
// The first group that is fm, ed or ol itself ends the desk. But while an ed
// holds unsaved work, which a y to fm's q clears, fm ended some other way, a
// crash say, and the desk stays for ed to save. A window manager ends only as
// fm ends well, by your q, and asks each window to close first (quits).
func (s *host) died(p *program) (done bool) {
	p.gone = true
	if p.term != nil {
		settle(p.term)
	}
	s.follow() // it may be called another by now
	switch {
	case !slices.Contains(s.programs, p): // its line went first
	case p.due:
		s.drop(p)
	case s.window(p) != nil: // and so its line stays
	case desk.Terminal(p.run.Text):
		s.word("close", "", p.run)
	case p.cons != nil && p.tree == nil:
		p.term = p.cons
	default:
		ends := s.desk.Ends(p.run, tree.Views.MatchString) &&
			len(state.Unsaved("none")) == 0
		if !s.manages {
			return ends
		}
		if p.well = ends && p.cmd.ProcessState.Success(); p.well {
			s.end(desk.Run{})
		}
	}
	return false
}
