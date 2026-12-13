// died takes the end of what ran in p, and says whether the window ends with
// it: the face's end, fm's, ends the frame and so each program. But while ed
// names unsaved work, which a y to fm's q clears, fm ended some other way, a
// crash say, and the frame stays for ed to save. Another pane's end is its
// own: a tab gives its place to the next (drop), and the eye moves on.
func (s *fr) died(p *pane) bool {
	p.gone = true
	switch {
	case s.drop(p):
	case p == s.face && state.Read(s.unsaved) == "":
		return true
	case s.order[s.eye] == p:
		s.focus(s.eye)
	}
	return false
}
