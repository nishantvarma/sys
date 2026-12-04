// slots is the frame's slots as the tab words see them (tabs.Turn): each
// one's tabs by name, the one in its place, the one there before it
// (put), and whether it is hidden
func (s *studio) slots() []tabs.Slot {
	var out []tabs.Slot
	for _, sl := range leaves(s.frame) {
		in, at := s.tabs[sl.Name], s.panes[sl.Name]
		t := tabs.Slot{Name: sl.Name, Shown: slices.Index(in, at),
			Last: slices.Index(in, at.before), Hidden: s.away(at)}
		for _, p := range in {
			t.Tabs = append(t.Tabs, p.tab)
		}
		out = append(out, t)
	}
	return out
}
