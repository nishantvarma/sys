// keep has each program go on for the line that is its own in d, by whatever
// name (desk.Heirs). One whose line went is hung up on as by a terminal that
// closes: what leads there is told, and the rest once that has ended. But one
// with a window is let be, and has a line again (seats); and so is one that X
// asked, for it ends in its own time, or runs on for another window.
func (s *host) keep(d *desk.Desk) {
	is := d.Heirs(s.desk)
	s.programs = slices.DeleteFunc(s.programs, func(p *program) bool {
		r, ok := is[p.run]
		if ok {
			p.run = r
		} else if !p.gone && p.cmd != nil && !p.closes &&
			s.window(p) == nil {
			p.cmd.Process.Signal(syscall.SIGHUP)
		}
		return !ok
	})
}
