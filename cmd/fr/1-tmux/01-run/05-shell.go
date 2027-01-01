// shell is the name of what runs in a pane at a shell's prompt.
func shell() string {
	sh, _ := tmux("show", "-gv", "default-shell")
	return filepath.Base(sh)
}
