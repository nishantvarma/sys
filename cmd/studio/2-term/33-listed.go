// listed is a frame's slots' tabs as tabs.List says them, a line each, a
// slot's in the order of its tab line, as gio's window says them
// (`cmd/gio/5-host/33-listed.go`): a mark (> the eye, * in its slot's place,
// + in sight beside that one, - out of sight), the slot, the tab's name, and
// the program running there, or - for none.
func (t *tmux) listed(win string, slots []tabs.Slot,
	panes map[string][]tabPane) (string, error) {
	out, err := t.run("list-panes", "-a", "-f", "#{==:#{@frame},"+win+"}",
		"-F", "#{pane_id} #{pane_current_command}")
	if err != nil {
		return "", err
	}
	runs := map[string]string{}
	for _, l := range strings.Split(out, "\n") {
		id, run, _ := strings.Cut(l, " ")
		runs[id] = run
	}
	var lines []string
	for _, s := range slots {
		at := place(panes[s.Name], win, "")
		for i, tp := range panes[s.Name] {
			mark, run := "-", runs[tp.pane]
			switch {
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
				s.Name, tp.name, run}, " "))
		}
	}
	return strings.Join(lines, "\n"), nil
}
