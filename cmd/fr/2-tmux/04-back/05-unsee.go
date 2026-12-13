// unsee says which tabs are out of sight, those parked in the back session,
// each by the process it started with, in the window's file of kind unseen,
// so that they hear nothing till they are shown
// (`lib/watch/1-watcher/05-unseen.go`). With no back session, none are.
func (w window) unsee() error {
	out, _ := tmux("list-panes", "-s", "-t", "="+w.back(), "-F",
		"#{pane_pid}")
	return state.Write(state.Path("unseen", w.id),
		strings.Join(strings.Fields(out), " "))
}
