// recall keeps, of each group in sight, the tab that was in sight there and is
// no more; of several the one that had the eye last (back).
func (s *host) recall(was []*program) {
	slices.Reverse(was)
	for _, p := range was {
		in := p.run.Group
		if s.spot(p.run) == nil && s.on(desk.Run{Group: in}) != nil {
			for _, o := range s.programs {
				o.before = o == p ||
					o.before && o.run.Group != in
			}
		}
	}
}
