// slotOf is the slot an item says: a name, then what runs there; or, with
// lines under it, its tabs, which take turns in it (tabOf). The room a
// slot takes is its place in the order (layout), unless its line writes
// a share before what runs there, 24%, as a side bar's does: that much
// of the room it shares with the slot beside it (shared).
func slotOf(n *outline.Node, named map[string]bool) (*slot, error) {
	name, cmd := split(n.Text)
	if err := fresh(n.ID, name, named); err != nil {
		return nil, err
	}
	s := &slot{name: name, at: n.ID}
	if lead, rest, _ := strings.Cut(cmd, " "); strings.HasSuffix(lead,
		"%") {
		s.share, _ = strconv.Atoi(strings.TrimSuffix(lead, "%"))
		if s.share < 1 || s.share > 99 {
			return nil, fmt.Errorf("%s: %s: a share is a part of"+
				" its room, 1%% to 99%%", n.ID, name)
		}
		cmd = strings.TrimSpace(rest)
	}
	if len(n.Kids) == 0 {
		s.cmd = cmd
		s.tabs = []*tab{{name: name, cmd: cmd, at: n.ID}}
		return s, nil
	}
	if cmd != "" {
		return nil, fmt.Errorf("%s: %s: runs nothing itself, for its"+
			" tabs do", n.ID, name)
	}
	for _, k := range n.Kids {
		tb, err := tabOf(k, named)
		if err != nil {
			return nil, err
		}
		s.tabs = append(s.tabs, tb)
	}
	s.cmd = s.tabs[0].cmd
	return s, nil
}
