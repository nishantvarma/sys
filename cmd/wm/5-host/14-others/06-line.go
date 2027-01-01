// line gives the tab of a window a line, the last on the desk (desk.Come): it
// has none, for it is new, or you took that out. Where it would put the tab
// with the eye away it is away itself, and rings. Your keys go along with a
// new one of the program that has them, and with no other.
func (s *host) line(o *other) bool {
	p := o.of
	if _, err := s.edit(func(d *desk.Desk) (desk.Run, error) {
		p.run = d.Come(cmp.Or(p.run.Name, filepath.Base(p.run.Group)),
			p.run.Text, o.By.Away)
		return p.run, nil
	}); err != nil {
		return false
	}
	s.programs = append(s.programs, p)
	p.rings = !o.By.Away && !s.seen(p)
	if by := s.window(s.eye); by != nil && by.By.Process != 0 &&
		by.By.Process == o.By.Process {
		s.word("go", "", p.run)
	}
	return true
}
