// slotsOf is a frame's slots as tabs.Turn sees them, with each slot's tab
// panes, the window's own first, for tmux lists the rest by their session's
// name. A slot with no tab in the window is the hidden panel, and its place
// is the tab it hid.
func (t *tmux) slotsOf(win, from string) ([]tabs.Slot,
	map[string][]tabPane, error) {
	here, err := t.run("list-panes", "-t", win, "-F", "#{@slot}")
	if err != nil {
		return nil, nil, err
	}
	out, err := t.run("list-panes", "-a", "-f",
		"#{==:#{@frame},"+win+"}", "-F", "#{@slot}")
	if err != nil {
		return nil, nil, err
	}
	out = here + "\n" + out
	var slots []tabs.Slot
	panes := map[string][]tabPane{}
	for _, name := range strings.Fields(out) {
		if _, seen := panes[name]; seen {
			continue
		}
		tps, err := t.tabsOf(win, name)
		if err != nil {
			return nil, nil, err
		}
		panes[name] = tps
		s := tabs.Slot{Name: name, Shown: place(tps, win, from),
			Last: -1}
		for _, tp := range tps {
			s.Tabs = append(s.Tabs, tp.name)
		}
		switch {
		case s.Shown >= 0:
			before := tps[s.Shown].before
			s.Last = slices.IndexFunc(tps, func(tp tabPane) bool {
				return tp.pane == before
			})
		case len(tps) > 0:
			s.Hidden, s.Shown = true, slices.Index(tps,
				t.hidden(win, tps))
		}
		slots = append(slots, s)
	}
	return slots, panes, nil
}
