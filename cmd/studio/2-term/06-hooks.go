// hooks are the hooks open sets, each with its command; plain unsets them.
// A pane's end fires pane-exited, but a tab's pane stays and fires
// pane-died, for closeVerb to show the next tab.
func hooks(end string) [][2]string {
	return [][2]string{{"window-layout-changed", ""}, {"pane-exited", end},
		{"pane-died", end}}
}
