// newTab opens a terminal in the panel, named by its pane's id, a number no
// tab had before (tabs.New), which it returns. It starts in the folder of the
// pane it is asked from, as click does (`sh/click:/the pane's own cwd/`), and
// is told nothing of the frame (told). put places it, in the shown tab's place
// (show) or beside it (join). A frame with no panel says so, and spawn then
// splits a pane, as it would anywhere.
func (t *tmux) newTab(win, pane string, cmd []string,
	put func(win, slot string, tp tabPane, from string) error) (string,
	error) {
	panel, _ := t.run("show", "-wqv", "-t", win, "@fr-panel")
	if panel == "" {
		return "", errors.New(
			"the frame has no panel: lay it out again")
	}
	dir, err := t.run("display", "-p", "-t", pane,
		"#{pane_current_path}")
	if err != nil {
		return "", err
	}
	p, err := t.park(win, dir, panel, "", cmd, nil)
	if err != nil {
		return "", err
	}
	return p, put(win, panel, tabPane{pane: p, name: p}, pane)
}
