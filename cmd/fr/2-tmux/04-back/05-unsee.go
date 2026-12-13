// unsee says which tabs are out of sight, those parked in the back session,
// each by the process it started with, in the window's file of kind unseen,
// so that they hear nothing till they are shown
// (`lib/watch/1-watcher/06-unseen.go`). With no back session, none are.
func (t *tmux) unsee(win string) error {
	out, _ := t.run("list-panes", "-s", "-t", "="+back(win), "-F",
		"#{pane_pid}")
	return state.Write(state.Path("unseen", win),
		strings.Join(strings.Fields(out), " "))
}
