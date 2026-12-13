// fullscreen asks the window manager to toggle the window's full screen,
// EWMH's _NET_WM_STATE_TOGGLE. wmctrl asks it, as spawn asks it of a window
// (`sh/spawn:/wmctrl -ir/`); an error has nowhere to be said here.
func (v *window) fullscreen() {
	x, ok := v.view.(gioapp.X11ViewEvent)
	if !ok || !x.Valid() {
		return
	}
	id := fmt.Sprintf("%#x", x.Window)
	go exec.Command("wmctrl", "-i", "-r", id,
		"-b", "toggle,fullscreen").Run()
}
