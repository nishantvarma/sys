// turn carries out in tmux the words that turn a frame's tabs, a word's and a
// press's; what each means is tabs.Turn's
// (`lib/tabs/1-turn/05-turn.go:/func Turn/`). It returns what they say: a new
// terminal's name, or with no word the frame's tabs (listed). split and stack
// also set @fr-down, whether the panel's terminals stand side by side or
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
	case tabs.Start:
		return t.newTab(win, pane, act.Run, func(win, slot string,
			tp tabPane, from string) error {
			if len(act.Run) > 0 {
				t.run("set", "-p", "-t", tp.pane, "@talks",
					"1")
			}
			return t.bars(win, slot)
		})
	case tabs.Split, tabs.Stack:
		stand := []string{"set", "-wu", "-t", win, "@fr-down"}
		if act.Do == tabs.Stack {
			stand = []string{"set", "-w", "-t", win,
				"@fr-down", "1"}
		}
		return t.newTab(win, pane, act.Run, func(win, slot string,
			tp tabPane, from string) error {
			if _, err := t.run(stand...); err != nil {
				return err
			}
			if err := t.join(win, slot, tp, from); err != nil {
				return err
			}
			_, err := t.run("select-pane", "-t", tp.pane)
			return err
		})
	case tabs.Show:
		err = t.show(win, act.Slot, panes[act.Slot][act.Tab], pane)
	case tabs.Bring:
		err = t.bring(win, act.Slot, panes[act.Slot][act.Tab], pane)
	case tabs.Join:
		err = t.join(win, act.Slot, panes[act.Slot][act.Tab], pane)
	case tabs.Break:
		tp := panes[act.Slot][act.Tab]
		if err = t.bring(win, act.Slot, tp, pane); err == nil {
			err = t.only(win, act.Slot, tp.pane)
		}
	case tabs.Close:
		err = t.closeTab(win, act.Slot, panes[act.Slot], act.Tab)
	}
	return "", err
}
