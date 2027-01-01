// asked does what a program asks for its window: the whole screen, while your
// keys are in its tab, or its own place again; or a look.
func (s *host) asked(a win.Asked) {
	i := slices.IndexFunc(s.others, func(o *other) bool {
		return o.Slot == a.Slot
	})
	if i < 0 {
		return
	}
	o := s.others[i]
	if o.of == nil { // it came with this
		s.seat(o)
	}
	switch {
	case o.of == nil:
	case a.What == win.Look:
		o.of.rings = o.of != s.eye
	case o.of == s.eye:
		s.whole = a.What == win.Full || a.What == win.Turn && !s.whole
	}
}
