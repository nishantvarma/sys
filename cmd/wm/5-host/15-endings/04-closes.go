// closes asks the windows that are to close, once each, and one with a dialog
// over it after that has gone. As the last goes so does the line, and who said
// it hears of that; or after the two seconds which window stays (stays).
func (s *host) closes() {
	was := s.endings
	s.endings = nil
	for _, e := range was {
		in, err := s.within(e.run), e.why
		e.in = slices.DeleteFunc(e.in, func(o *other) bool {
			return !slices.Contains(in, o)
		})
		for _, o := range e.in {
			waits := slices.ContainsFunc(e.in,
				func(k *other) bool {
					return k.over && k.of == o.of
				})
			if err != nil || e.asked[o] || !o.By.Closes ||
				waits && !o.over {
				continue
			}
			e.asked[o] = true
			if s.close(o.Slot); o.of != nil {
				o.of.closes = true
			}
		}
		switch {
		case err != nil:
		case len(in) > 0 && time.Now().Before(e.by):
			s.endings = append(s.endings, e)
			continue
		case len(in) > 0:
			err = s.stays(in[0])
		case e.run.Group != "" && s.screen.For(e.run).Run.Is(e.run):
			_, err = s.word("close", "%"+e.run.Path(), desk.Run{})
		}
		r := state.Reply{}
		if err != nil {
			r.Err = err.Error()
		}
		if e.to != nil {
			s.replies = append(s.replies,
				func() { reply(e.to, r) })
		} else {
			s.notice = cmp.Or(r.Err, s.notice)
		}
	}
}
