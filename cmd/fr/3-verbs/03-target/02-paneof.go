// paneOf is the pane of the tab called name, wherever it waits, for a tab's
// name means one tab whichever its slot shows; else what the slot of that name
// shows.
func paneOf(name string) (string, error) {
	w, err := target()
	if err != nil {
		return "", err
	}
	out, err := w.panes("#{==:#{@tab},"+name+"}", "#{pane_id}")
	if err != nil {
		return "", err
	}
	if p, _, _ := strings.Cut(out, NL); p != "" {
		return p, nil
	}
	return w.slotPane(name)
}
