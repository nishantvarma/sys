// keyed is the slot that has the keys while the eye is on a program: that of
// the window in its tab that was used last, a dialog say, but no splash; or
// else what fills the tab (slot).
func (s *host) keyed(p *program) int {
	slot := s.slot(p)
	for _, o := range s.others {
		if o.of == p && p != nil && !o.By.Splash {
			slot = o.Slot
		}
	}
	return slot
}
