// quit ends fm, and the desk with it where fm is the first of its groups
// (`cmd/wm/5-host/07-handle/04-died.go`). While eds hold files unsaved
// there (`cmd/ed/7-loop/13-mark.go`), it asks whether to discard them
// (tree.Sure), and y puts their texts in gone (take); a desk whose fm ends
// with one still there, as after a crash, stays for ed to save.
func (m *fm) quit() {
	files := state.Unsaved(m.win)
	if !m.desk || len(files) == 0 {
		m.done = true
		return
	}
	var names, texts []string
	for _, f := range files {
		names = append(names, filepath.Base(f))
		texts = append(texts, state.Text(m.win, f))
	}
	if !tree.Sure(m.ui, "discard unsaved "+strings.Join(names, " ")) {
		return
	}
	// what is held may have changed as it was asked
	if !slices.Equal(state.Unsaved(m.win), files) {
		m.quit()
		return
	}
	m.done = m.take(texts...)
}
