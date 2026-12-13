// windowed is whether verbs go to sys's window: $FR_WINDOW is none, as the
// window sets it for what it starts, and as any program, in a tmux pane too,
// may set it to reach the window. Otherwise a verb reaches the frame fr laid
// out last in tmux (target).
func windowed() bool {
	return os.Getenv("FR_WINDOW") == "none"
}
