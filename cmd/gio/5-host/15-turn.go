// turn does to a slot's tabs what studio tab asks, or what a press on a tab
// line names. tabs.Turn says what each word means
// (`lib/tabs/1-turn/05-turn.go:/func Turn/`); turn carries it out. A terminal
// made returns its name, by which an agent sends to it and reads it, and no
// word the frame's tabs (listed).
func (s *studio) turn(slot string, words []string) (string, error) {
	act, err := tabs.Turn(s.slots(), slot, words)
	if err != nil {
		return "", err
	}
	switch act.Do {
	case tabs.List:
		return s.listed(), nil
	case tabs.New:
		return s.newterm(act.Run, s.show)
	case tabs.Split, tabs.Stack:
		return s.newterm(act.Run, func(slot string, p *pane) {
			s.down = act.Do == tabs.Stack
			s.join(slot, p)
		})
	case tabs.Join:
		s.join(act.Slot, s.tabs[act.Slot][act.Tab])
	case tabs.Break:
		s.only(act.Slot)
	case tabs.Close:
		s.closetab(act.Slot)
	case tabs.Show:
		s.show(act.Slot, s.tabs[act.Slot][act.Tab])
	}
	return "", nil
}
