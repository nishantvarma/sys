// marked is the pane that you marked, or nil.
func marked() *pane {
	if is, _ := tmux("display", "-p", "#{pane_marked_set}"); is != "1" {
		return nil
	}
	return paneAt("{marked}")
}
