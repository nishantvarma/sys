// fullscreen asks the window manager to turn the window's full screen, on
// or off, EWMH's _NET_WM_STATE_TOGGLE, naming the window by its id; by
// wmctrl, as spawn asks it of a window (`sh/spawn:/wmctrl -ir/`). An
// error has no line to be said on here
func (v *window) fullscreen() {
	x, ok := v.view.(gioapp.X11ViewEvent)
	if !ok || !x.Valid() {
		return
	}
	id := fmt.Sprintf("%#x", x.Window)
	go exec.Command("wmctrl", "-i", "-r", id,
		"-b", "toggle,fullscreen").Run()
}
