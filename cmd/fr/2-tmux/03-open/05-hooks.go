// hooks are the hooks an open sets, each with its command; plain unsets them.
// window-layout-changed is emptied, for `tmux/conf:/window-layout-changed/`
// would lay the window out again as panes come and go, undoing the frame. A
// pane's end fires pane-exited, but a tab's pane stays and fires pane-died,
// for closeVerb to show the next tab.
func hooks(end string) [][2]string {
	return [][2]string{{"window-layout-changed", ""}, {"pane-exited", end},
		{"pane-died", end}}
}
