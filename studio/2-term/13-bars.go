// bars puts a slot's tabs on the border over each of its panes, @bar,
// each pane's own lit, the panel's terminals named by their place; and,
// once a slot has a bar, the frame's window draws each pane's border so,
// over it, which says nothing over a pane with no bar.
func (t *tmux) bars(win, slot string) error {
	tps, err := t.tabsOf(win, slot)
	if err != nil {
		return err
	}
	panel, _ := t.run("show", "-wqv", "-t", win, "@studio-panel")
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
