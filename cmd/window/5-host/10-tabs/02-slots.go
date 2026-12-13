// slots is the frame's slots as tabs.Turn and tabs.Listed see them.
func (s *fr) slots() []tabs.Slot {
	var out []tabs.Slot
	for _, sl := range leaves(s.frame) {
		in, at := s.tabs[sl.Name], s.panes[sl.Name]
		t := tabs.Slot{Name: sl.Name, Shown: slices.Index(in, at),
			Last: slices.Index(in, at.before), Panel: sl.Panel,
			Hidden: s.away(at)}
		for _, p := range in {
			t.Tabs = append(t.Tabs, tabs.Tab{Name: p.tab,
				Label: p.label, Run: p.running(),
				Talks: p.talks, Sight: s.seen(p),
				Eye: p == s.order[s.eye]})
		}
		out = append(out, t)
	}
	return out
}
