// put gives tab tp the place of pane old, which goes out of sight, and tp
// keeps it as @before, for Tab to go back to (tabs.Turn's last). A zoomed
// pane's zoom goes to tp (-Z), as in sys's window.
func put(tp tabPane, old string) error {
	if _, err := tmux("swap-pane", "-d", "-Z", "-s", tp.pane, "-t",
		old); err != nil {
		return err
	}
	return set("-p", tp.pane, "@before", old)
}
