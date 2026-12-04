// slotsOf is a frame's slots as the tab words see them (tabs.Turn), said
// from pane from: each slot's tabs, wherever they wait (tabsOf), the one
// in its place (place), and the one there before it, which that one
// keeps (show); and the panes they are in, by slot. A slot none of whose
// tabs is in the window is the panel, hidden, its place the tab it hid
// (hidden).
func (t *tmux) slotsOf(win, from string) ([]tabs.Slot,
	map[string][]tabPane, error) {
	out, err := t.run("list-panes", "-a", "-f",
		"#{==:#{@frame},"+win+"}", "-F", "#{@slot}")
	if err != nil {
		return nil, nil, err
	}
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
