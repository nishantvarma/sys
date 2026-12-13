// asks has the window manager change the window's state, by EWMH's words:
// toggle,fullscreen, or add,demands_attention, a look at a bell, which it
// takes back once the window has the keys. wmctrl asks it, as spawn asks it of
// a window (`sh/spawn:/wmctrl -ir/`); an error has nowhere to be said here.
func (v *window) asks(state string) {
	if x, ok := v.view.(gioapp.X11ViewEvent); ok && x.Valid() {
		go exec.Command("wmctrl", "-i", "-r",
			fmt.Sprintf("%#x", x.Window), "-b", state).Run()
	}
}
