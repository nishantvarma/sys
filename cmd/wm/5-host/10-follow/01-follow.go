// follow reads the desk's text, and has the screen and what runs stand for it:
// a program goes on for its line (keep), and a tab that shows first begins to
// run, once the hand lets go. Where the one with the eye is out of sight now,
// the one that had it last in its group has it, or where none there is in
// sight in the group that has the place of that, or in the one that both are
// in, and at last on the desk. Where the text cannot be read, or laid, all
// stays as it was, and what is wrong is said (paint).
func (s *host) follow() {
	d, err := s.load()
	if err == nil && s.hand != nil {
		s.knows(d)
		_, err = s.hand(d)
		clear(d.By) // for keep has it, and nothing is put away yet
	}
	var now *desk.Spot
	if err == nil {
		now, err = d.Lay(s.w, s.h)
	}
	if s.wrong = cmp.Or(err, s.stuck); err != nil {
		return
	}
	was := s.sight()
	s.keep(d)
	s.desk, s.screen = d, now
	for _, g := range now.Kids {
		if !slices.Contains(s.raised, g.Line.Name) {
			s.raised = append(s.raised, g.Line.Name)
		}
	}
	for _, at := range now.Shown() {
		r := at.Run
		if r.Text == "" || s.hand != nil || s.program(r) != nil ||
			desk.Window(r.Text) != 0 || slices.ContainsFunc(
			s.others, func(o *other) bool { // it has a line again
				return o.of != nil && o.of.run.Is(r)
			}) {
			continue
		}
		s.start(r)
	}
	s.recall(was)
	if s.seen(s.eye) {
		return
	}
	var next *program
	for in := now.For(s.eye.run); in != nil && next == nil; in = in.In {
		next = s.on(in.Run)
		if by, ok := d.By[in.Run.Path()]; ok && next == nil {
			next = s.on(desk.Run{Group: by})
		}
	}
	had := s.eye
	s.give(cmp.Or(next, nobody()))
	s.lent = had
}
