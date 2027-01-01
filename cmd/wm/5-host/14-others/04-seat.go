// seat says which tab a window is in:
//
//	that of the line which says its number, as wm wrote it
//	that of the window which it is a dialog of, over that
//	that of the line whose program made it, if it has no window yet and no
//	return was typed there, for what you ask for at a prompt is not the
//	prompt's; and a splash lies over that, or over none
//	or else one of its own, which has no line yet (line)
func (s *host) seat(o *other) {
	o.over = false
	for _, r := range s.screen.Runs() {
		if desk.Window(r.Text) != o.Slot {
			continue
		}
		if o.of = s.program(r); o.of == nil {
			o.of = bare(r, o.name())
			s.programs = append(s.programs, o.of)
		}
		return
	}
	for _, k := range s.others {
		if k.Slot == o.By.For && k != o && k.of != nil {
			o.of, o.over = k.of, true
			return
		}
	}
	session, _ := unix.Getsid(o.By.Process)
	p := s.leads(session)
	if o.By.Splash {
		if o.of, o.over = p, true; p != nil {
			s.said(p)
		}
		return
	}
	if p != nil && p.cons == nil && !p.entered && s.window(p) == nil {
		o.of = p
		s.said(p)
		return
	}
	o.of = bare(desk.Run{Group: o.name(),
		Text: fmt.Sprintf("%#x", o.Slot)}, o.name())
}
