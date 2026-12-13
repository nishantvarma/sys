// hidden is the first tab that hide stowed, else the first.
func (t *tmux) hidden(win string, tps []tabPane) tabPane {
	was, _ := t.run("show", "-wqv", "-t", win, "@studio-hidden")
	for _, pane := range strings.Fields(was) {
		for _, tp := range tps {
			if tp.pane == pane {
				return tp
			}
		}
	}
	return tps[0]
}
