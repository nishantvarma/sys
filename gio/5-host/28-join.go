// join shows a slot's tab p with the one in its place, after it, with
// the eye on it, as tmux joins a pane to a window: the room is theirs
// alike, and each keeps its name, which studio send and read reach it
// by (paneOf). One shown already takes the eye alone, and one whose
// shell ended gives p its place (show)
func (s *studio) join(slot string, p *pane) {
	at := s.panes[slot]
	if !at.gone && !slices.Contains(s.order, p) {
		i := slices.Index(s.order, at) + 1
		s.arrange(slices.Insert(slices.Clone(s.order), i, p))
		p.cols, p.high = 0, 0
	}
	s.show(slot, p)
}
