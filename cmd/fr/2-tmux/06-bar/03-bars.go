// bars sets a slot's tab line, @bar, on each of its panes, lighting its
// own tab, and says which tabs are now out of sight (unsee). Once any slot
// has a line, the window draws @bar on every top border, empty over a pane
// with none.
func (t *tmux) bars(win, slot string) error {
	if err := t.unsee(win); err != nil {
		return err
	}
	tps, err := t.tabsOf(win, slot)
	if err != nil {
		return err
	}
	panel, _ := t.run("show", "-wqv", "-t", win, "@fr-panel")
	var names []string
	for i, tp := range tps {
		name := tp.name
		if slot == panel {
			name = strconv.Itoa(i + 1) // a terminal, by its place
		}
		names = append(names, name)
	}
	for i, tp := range tps {
		if _, err := t.run("set", "-p", "-t", tp.pane, "@bar",
			bar(names, i, slot == panel)); err != nil {
			return err
		}
	}
	if bar(names, 0, slot == panel) == "" {
		return nil
	}
	for _, o := range [][2]string{{"pane-border-status", "top"},
		{"pane-border-format", "#{@bar}"}} {
		if _, err := t.run("set", "-w", "-t", win, o[0],
			o[1]); err != nil {
			return err
		}
	}
	return nil
}
