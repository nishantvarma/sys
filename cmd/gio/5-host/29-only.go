// only leaves a slot showing just the tab in its place, the others out of
// sight, still its tabs. It is tmux's break.
func (s *studio) only(slot string) {
	for _, p := range s.shown(slot) {
		if p != s.panes[slot] {
			s.leave(p)
		}
	}
}
