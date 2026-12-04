// turn is what is asked of a frame's tabs, the words each host takes
// alike, l's and a press on a tab line's button: what each means is
// tabs.Turn's (`tabs/tabs.go:/func Turn/`), carried out here in tmux, the eye
// going to the tab shown (show), or to the one brought in with it
// (join), a terminal the panel's, opened in the folder of the pane asked
// from (newTab); split and stack say how the panel's stand, side by side
// or one above another, as a terminal is placed, which the window
// keeps, @studio-down. Bare, it says the slot's tabs, the one in its
// place marked *, and + one shown with it, as gio's window marks them
// (`gio/5-host/34-listed.go`). Told the window, the frame's host is
// gio's, which the words are put to (windowed), and which says every
// slot's tabs, a line each, the name of a terminal new, split or stack
// made, or why it does not do a word.
func turn(slot, pane string, args []string) error {
	word := ""
	if len(args) > 0 {
		word = args[0]
	}
	if windowed() {
		out, err := ask("tab", slot, args...)
		if out != "" {
			fmt.Println(out)
		}
		return err
	}
	if pane == "" {
		return errors.New("not in a frame")
	}
	t := &tmux{}
	win, _ := t.run("display", "-p", "-t", pane, "#{@frame}")
	if win == "" {
		return errors.New("not in a frame")
	}
	if slot == "" {
		slot, _ = t.run("display", "-p", "-t", pane, "#{@slot}")
	}
	slots, panes, err := t.slotsOf(win, pane)
	if err != nil {
		return err
	}
	in := slices.IndexFunc(slots, func(s tabs.Slot) bool {
		return s.Name == slot
	})
	if word == "" {
		if in < 0 {
			return errors.New("not in a frame's slot")
		}
		s := slots[in]
		for i, name := range s.Tabs {
			mark := " "
			switch {
			case i == s.Shown && !s.Hidden:
				mark = "*"
			case panes[slot][i].window == win:
				mark = "+"
			}
			fmt.Println(mark + " " + name)
		}
		return nil
	}
	act, err := tabs.Turn(slots, slot, args)
	if err != nil {
		return err
	}
	switch act.Do {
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
		return t.show(win, act.Slot, panes[act.Slot][act.Tab], pane)
	case tabs.Join:
		return t.join(win, act.Slot, panes[act.Slot][act.Tab], pane)
	case tabs.Break:
		return t.only(win, act.Slot, pane)
	case tabs.Close:
		return t.closeTab(win, act.Slot, panes[act.Slot],
			slots[in].Shown)
	}
	return nil
}
