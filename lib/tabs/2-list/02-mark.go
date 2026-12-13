// mark says where tab i of s stands: > has the eye, * is in its slot's place,
// + is in sight beside that one, - is out of sight, < is so and was in its
// slot's place before, and _ is in its slot's place once the hidden panel
// shows.
func (s Slot) mark(i int) string {
	switch t := s.Tabs[i]; {
	case s.Hidden && i == s.Shown:
		return "_"
	case !s.Hidden && !t.Sight && i == s.Last:
		return "<"
	case !t.Sight:
		return "-"
	case t.Eye:
		return ">"
	case i == s.Shown:
		return "*"
	}
	return "+"
}
