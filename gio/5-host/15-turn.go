// turn does to the frame's tabs what studio tab asks of a slot's, or a
// press on a tab line's button names: what each word means is tabs.Turn's
// (`tabs/tabs.go:/func Turn/`), as in tmux, carried out here, the eye
// going to the tab shown (show), or to the one put beside it (join); a
// terminal made says its name, which an agent sends to and reads by; a
// word it does not do is the error, with why, for the one who asked
func (s *studio) turn(slot string, words []string) (string, error) {
	act, err := tabs.Turn(s.slots(), slot, words)
	if err != nil {
		return "", err
	}
	switch act.Do {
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
