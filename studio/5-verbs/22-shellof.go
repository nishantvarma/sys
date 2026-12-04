// shellOf is the pane whose shell takes what a pane hands on: its
// frame's panel, shown again if hidden, the eye to go there with it;
// else, in a window of no frame, the pane beside it, the last, or,
// alone there, the pane itself.
func shellOf(t *tmux, pane string) (dst string, eye bool) {
	if win, _ := t.run("display", "-p", "-t", pane,
		"#{@frame}"); win != "" {
		turnPanel(pane, []string{"show"})
		slot, _ := t.run("show", "-wqv", "-t", win, "@studio-panel")
		if p, err := slotPane(t, win, slot); err == nil {
			return p, true
		}
	}
	win, _ := t.run("display", "-p", "-t", pane, "#{window_id}")
	if p, err := t.run("display", "-p", "-t", win+".{last}",
		"#{pane_id}"); err == nil && p != "" {
		return p, false
	}
	return pane, false
}
