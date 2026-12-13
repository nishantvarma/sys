// does carries out an act on the frame's tabs, asked from pane, and returns
// the name of a terminal it made. A tab made is then placed as one that was
// there is: new goes to it, and split and stack show it with those in sight.
// sys's window does the same its own way
// (`cmd/window/5-host/10-tabs/01-turn.go`).
func (w window) does(pane string, act tabs.Act,
	panes map[string][]tabPane) (name string, err error) {
	var ps []tabPane
	var tp tabPane
	switch act.Do {
	case tabs.None:
		return "", nil
	case tabs.New, tabs.Start, tabs.Split, tabs.Stack:
		if tp, err = w.newTab(pane, act.Run); err != nil {
			return "", err
		}
		name = tp.Name
	default:
		for _, at := range act.Tabs {
			ps = append(ps, panes[act.Slot][at])
		}
		tp = ps[0]
	}
	switch act.Do {
	case tabs.New, tabs.Go:
		err = w.goTo(tp)
	case tabs.Show:
		err = w.show(tp)
	case tabs.Split, tabs.Stack:
		err = w.split(tp, act.Do == tabs.Stack)
	case tabs.Only:
		err = w.only(ps...)
	case tabs.Close:
		err = w.closeTab(panes[act.Slot], act.Tabs[0])
	case tabs.Start:
		if len(act.Run) > 0 {
			set("-p", tp.pane, "@talks", "1")
		}
		err = w.bars(tp.slot)
	}
	if err != nil && name != "" {
		// a program that ended before its tab was placed ran, so its
		// pane, gone since, is no error
		if at, _ := fact(tp.pane, "#{pane_id}"); at == "" {
			err = nil
		}
	}
	return name, err
}
