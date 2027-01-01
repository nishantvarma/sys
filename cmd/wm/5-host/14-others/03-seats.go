// seats does one thing that is to do for no line to say the number of a window
// that is not there, or which a line before has, or which X gave to another
// since; and for each window to have a tab (seat), and each such tab a line
// (line), the oldest first. It is false where nothing is to do. What goes does
// so first, or the lines pile up where windows come and go faster than they
// have theirs. Of many that come at once each is a step, so that what else
// there is to do goes on meanwhile (draw).
func (s *host) seats() bool {
	if !s.manages {
		return false
	}
	there := map[int]*other{}
	for _, o := range s.others {
		there[o.Slot] = o
	}
	for _, r := range s.screen.Runs() {
		n := desk.Window(r.Text)
		if n == 0 {
			continue
		}
		o := there[n]
		if o != nil && !slices.Contains(s.programs, o.of) {
			o.of = nil // seated before the text was laid (asked)
		}
		if o != nil && o.of == nil {
			if p := s.program(r); p != nil && p.is != o.name() {
				o = nil
			}
		}
		if o == nil {
			_, err := s.word("close", "%"+r.Path(), desk.Run{})
			return err == nil
		}
		delete(there, n)
	}
	for _, o := range s.others {
		if o.of == nil || o.over { // whose tab may have gone
			s.seat(o)
		}
		if !o.over && !slices.Contains(s.programs, o.of) {
			return s.line(o)
		}
	}
	return false
}
