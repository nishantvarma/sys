// listed is a frame's slots' tabs as tabs.List says them, a line each, a
// slot's in the order of its tab line, as gio's window says them
// (`cmd/gio/5-host/11-tabs/03-listed.go`): a mark (> the eye, * in its slot's
// place, + in sight beside that one, - out of sight, < so and in its slot's
// place before, _ in its slot's place once the hidden panel shows), the slot,
// which is panel for the panel's, the tab's name, and the program running
// there, or - for none, and then talks, if it was started to be talked to.
func (t *tmux) listed(win string, slots []tabs.Slot,
	panes map[string][]tabPane) (string, error) {
	out, err := t.run("list-panes", "-a", "-f", "#{==:#{@frame},"+win+"}",
		"-F", "#{pane_id} #{pane_current_command} #{@talks}")
	if err != nil {
		return "", err
	}
	runs := map[string]string{}
	for _, l := range strings.Split(out, "\n") {
		id, run, _ := strings.Cut(l, " ")
		run, talks := strings.CutSuffix(run, " 1")
		if run = strings.TrimSpace(run); talks {
			run += " talks"
		}
		runs[id] = run
	}
	var lines []string
	panel, _ := t.run("show", "-wqv", "-t", win, "@fr-panel")
	for _, s := range slots {
		name := s.Name
		if name == panel {
			name = "panel"
		}
		at := place(panes[s.Name], win, "")
		for i, tp := range panes[s.Name] {
			mark, run := "-", runs[tp.pane]
			switch {
			case s.Hidden && i == s.Shown:
				mark = "_"
			case tp.window != win && i == s.Last:
				mark = "<"
			case tp.window != win:
			case tp.eye:
				mark = ">"
			case i == at:
				mark = "*"
			default:
				mark = "+"
			}
			if run == "" {
				run = "-"
			}
			lines = append(lines, strings.Join([]string{mark,
				name, tp.name, run}, " "))
		}
	}
	return strings.Join(lines, "\n"), nil
}
