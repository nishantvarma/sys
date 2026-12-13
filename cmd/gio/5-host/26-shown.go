// shown are the tabs a slot shows, in the order they stand; more than one
// after a join (join).
func (s *studio) shown(slot string) []*pane {
	var out []*pane
	for _, p := range s.order {
		if p.name == slot {
			out = append(out, p)
		}
	}
	return out
}
