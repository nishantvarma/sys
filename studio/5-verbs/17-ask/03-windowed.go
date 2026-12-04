// windowed is whether studio's verbs are for the frame of gio's window,
// which keeps its own slots and is asked for them (ask), where tmux
// keeps a pane for each: told the window's name, $STUDIO_WINDOW none
// (state.Pane), as what gio starts is, and as a program anywhere says
// it to reach the window, one in a tmux pane among them. Told nothing,
// a verb that names a slot reaches the frame tmux laid out last
// (target).
func windowed() bool {
	return os.Getenv("STUDIO_WINDOW") == "none"
}
