// turn does to a slot's tabs what fr tab asks, or what a press on a tab line
// names, and returns the name of a terminal it made, by which an agent sends
// to it and reads it, or with no word the frame's tabs (tabs.Listed). What
// each word means is tabs.Turn's (`lib/tabs/1-turn/06-turn.go:/func Turn/`). A
// tab made is then placed as one that was there is, as fr does it in tmux
// (`cmd/fr/3-verbs/07-tab/03-does.go`).
func (s *fr) turn(slot string, words []string) (name string, err error) {
	slots := s.slots()
	act, err := tabs.Turn(slots, slot, words)
	if err != nil {
		return "", err
	}
	var p *pane
	var ps []*pane
	switch act.Do {
	case tabs.None:
		return "", nil
	case tabs.List:
		return tabs.Listed(slots), nil
	case tabs.New, tabs.Start, tabs.Split, tabs.Stack:
		if p, err = s.newTab(act.Run); err != nil {
			return "", err
		}
		name = p.tab
	default:
		for _, i := range act.Tabs {
			ps = append(ps, s.tabs[act.Slot][i])
		}
		p = ps[0]
	}
	switch act.Do {
	case tabs.New, tabs.Go:
		s.goTo(p)
	case tabs.Show:
		s.show(p)
	case tabs.Split, tabs.Stack:
		s.split(p, act.Do == tabs.Stack)
	case tabs.Only:
		s.hidden = s.hidden && p.name != s.panel
		s.only(ps...)
	case tabs.Close:
		s.closeTab(p)
	case tabs.Start:
		p.talks = len(act.Run) > 0
		if s.panes[p.name].gone { // it would keep a dead place
			s.only(p)
		}
	}
	return name, nil
}
