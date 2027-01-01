// filled hears of the window in a slot: in that of a terminal; or of one that
// came by itself, or says another thing of itself, or has gone. What that does
// to the desk waits for the next picture (seats).
func (s *host) filled(f win.Filled) {
	for _, p := range s.programs {
		if p.slot == f.Slot {
			p.filled = f.Now
			s.said(p)
			return // for said changes them
		}
	}
	i := slices.IndexFunc(s.others, func(o *other) bool {
		return o.Slot == f.Slot
	})
	switch {
	case i < 0 && f.By != nil:
		s.others = append(s.others, &other{Filled: f})
	case i >= 0 && f.Now:
		s.others[i].Filled = f
	case i >= 0:
		if o := s.others[i]; !o.over && o.of == s.eye {
			s.whole = false
		}
		if s.quits() {
			s.left = append(s.left, s.others[i].By.Process)
			s.since = time.Now()
		}
		s.others = slices.Delete(s.others, i, i+1)
	}
}
