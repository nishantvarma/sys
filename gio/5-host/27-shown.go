// shown are the tabs a slot shows, in the order they stand: together,
// when it shows more than one (join)
func (s *studio) shown(slot string) []*pane {
	var out []*pane
	for _, p := range s.order {
		if p.name == slot {
			out = append(out, p)
		}
	}
	return out
}
