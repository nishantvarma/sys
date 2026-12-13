// Socket is where gio's window, the window outside tmux (Pane), listens
// for what studio asks of it: the state of kind socket of window none.
func Socket() string {
	return Path("socket", "none")
}
