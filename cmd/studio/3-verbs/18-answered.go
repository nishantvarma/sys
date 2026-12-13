// answered puts err on tmux's message line and returns nil: a binding has
// no terminal to read it on, and tmux would show it over the pane as a
// job's output.
func answered(pane string, err error) error {
	if err != nil {
		(&tmux{}).run("display-message", "-t", pane,
			"studio: "+err.Error())
	}
	return nil
}
