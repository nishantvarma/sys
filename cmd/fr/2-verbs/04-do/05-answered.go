// answered says what is wrong on tmux's message line too, and returns nil: a
// key and a press have no terminal to read it on, and tmux would put the end
// of a job that failed over the pane. -l has tmux read no format in it.
func answered(pane string, err error) error {
	if err != nil {
		fmt.Fprintln(os.Stderr, "fr:", err)
		tmux("display", "-l", "-t", pane, "fr: "+err.Error())
	}
	return nil
}
