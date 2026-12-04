// only leaves a slot the one tab in its place, the others it shows
// beside it out of sight again, tabs as before: tmux's break, by the
// name vi gives it
func (s *studio) only(slot string) {
	for _, p := range s.shown(slot) {
		if p != s.panes[slot] {
			s.leave(p)
		}
	}
}
