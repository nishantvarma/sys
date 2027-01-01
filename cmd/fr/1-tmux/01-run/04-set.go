// set is the command that keeps something on a pane.
func set(pane, option, value string) []string {
	return []string{"set", "-p", "-t", pane, option, value}
}
