// turn carries out in tmux the words that turn a frame's tabs, l's and a
// press's; what each means is tabs.Turn's
// (`lib/tabs/1-turn/05-turn.go:/func Turn/`). It returns what they say: a new
// terminal's name, or with no word the frame's tabs (listed). split and stack
// also set @studio-down, whether the panel's terminals stand side by side or
// one above another. In gio's window the words go to the window instead.
func turn(slot, pane string, args []string) (string, error) {
	if windowed() {
		return ask("tab", slot, args...)
	}
	if pane == "" {
		return "", errors.New("not in a frame")
	}
	t := &tmux{}
	win, _ := t.run("display", "-p", "-t", pane, "#{@frame}")
	if win == "" {
		return "", errors.New("not in a frame")
	}
	if slot == "" {
		slot, _ = t.run("display", "-p", "-t", pane, "#{@slot}")
	}
	slots, panes, err := t.slotsOf(win, pane)
	if err != nil {
		return "", err
	}
	act, err := tabs.Turn(slots, slot, args)
	if err != nil {
		return "", err
	}
	switch act.Do {
	case tabs.List:
		return t.listed(win, slots, panes)
	case tabs.New:
		return t.newTab(win, pane, act.Run, t.show)
	case tabs.Split, tabs.Stack:
		stand := []string{"set", "-wu", "-t", win, "@studio-down"}
		if act.Do == tabs.Stack {
			stand = []string{"set", "-w", "-t", win,
				"@studio-down", "1"}
		}
		return t.newTab(win, pane, act.Run, func(win, slot string,
			tp tabPane, from string) error {
			if _, err := t.run(stand...); err != nil {
				return err
			}
			return t.join(win, slot, tp, from)
		})
	case tabs.Show:
		err = t.show(win, act.Slot, panes[act.Slot][act.Tab], pane)
	case tabs.Join:
		err = t.join(win, act.Slot, panes[act.Slot][act.Tab], pane)
	case tabs.Break:
		err = t.only(win, act.Slot, pane)
	case tabs.Close:
		in := slices.IndexFunc(slots, func(s tabs.Slot) bool {
			return s.Name == act.Slot
		})
		err = t.closeTab(win, act.Slot, panes[act.Slot],
			slots[in].Shown)
	}
	return "", err
}
