// windowed is whether verbs go to gio's window: $STUDIO_WINDOW is none, as
// gio sets it for what it starts, and as any program, in a tmux pane too,
// may set it to reach the window. Otherwise a verb reaches the frame
// studio laid out last in tmux (target).
func windowed() bool {
	return os.Getenv("STUDIO_WINDOW") == "none"
}
