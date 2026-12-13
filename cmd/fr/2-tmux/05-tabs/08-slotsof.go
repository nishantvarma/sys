// slotsOf is the frame's slots as tabs.Turn sees them, with each slot's tab
// panes, the window's own first, for tmux lists the rest by their session's
// name. A slot with no tab in the window is the hidden panel, and its place
// is the tab it hid.
func (w window) slotsOf(from string) ([]tabs.Slot, map[string][]tabPane,
	error) {
	here, err := tmux("list-panes", "-t", w.id, "-F", "#{@slot}")
	if err != nil {
		return nil, nil, err
	}
	all, err := w.panes("1", "#{@slot}")
	if err != nil {
		return nil, nil, err
	}
	var slots []tabs.Slot
	panel, panes := w.panel(), map[string][]tabPane{}
	for _, name := range strings.Fields(here + NL + all) {
		if _, seen := panes[name]; seen {
			continue
		}
		tps, err := w.tabsOf(name)
		if err != nil {
			return nil, nil, err
		}
		panes[name] = tps
		s := tabs.Slot{Name: name, Panel: name == panel,
			Shown: place(tps, from), Last: -1}
		for _, tp := range tps {
			s.Tabs = append(s.Tabs, tp.Tab)
		}
		switch {
		case s.Shown >= 0:
			s.Last = tabAt(tps, tps[s.Shown].before)
		case len(tps) > 0:
			s.Hidden = true
			s.Shown = tabAt(tps, w.shows(tps)[0].pane)
		}
		slots = append(slots, s)
	}
	return slots, panes, nil
}
