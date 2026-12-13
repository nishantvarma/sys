// newTab opens a terminal out of sight in the panel, named by its pane's id, a
// number no tab had before (tabs.New). It starts in the folder of the pane it
// is asked from, as click does (`sh/click:/the pane's own cwd/`), and is told
// nothing of the frame (told). A frame with no panel says so, and spawn then
// splits a pane, as it would anywhere.
func (w window) newTab(from string, cmd []string) (tabPane, error) {
	panel := w.panel()
	if panel == "" {
		return tabPane{}, errors.New(
			"the frame has no panel: lay it out again")
	}
	dir, err := fact(from, "#{pane_current_path}")
	if err != nil {
		return tabPane{}, err
	}
	p, err := w.park(dir, panel, "", cmd, nil)
	return tabPane{slot: panel, pane: p, Tab: tabs.Tab{Name: p}}, err
}
