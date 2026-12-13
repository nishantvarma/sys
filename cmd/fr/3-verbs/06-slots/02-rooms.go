func (f *frame) rooms(slots []*slot) []tabs.Room {
	out := make([]tabs.Room, len(slots))
	for i, s := range slots {
		out[i] = tabs.Room{Name: s.name, Weight: s.share, Run: s.cmd,
			Kids: f.rooms(s.kids), Panel: s == f.panel,
			Face: s == f.face()}
		if len(s.tabs) > 1 {
			for _, tb := range s.tabs {
				out[i].Tabs = append(out[i].Tabs,
					tabs.Room{Name: tb.name, Run: tb.cmd})
			}
		}
	}
	return out
}
