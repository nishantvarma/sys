// windowVerb opens thing in sys's window, as zed opens a file in the zed
// already running: a window that answers on its socket is raised and handed
// thing, as a right click hands a word. With none, cur says thing, and a
// window starts on its folder (launch). Either way thing is said to the
// window's frame, none, outside tmux, so cur is the window's from wherever it
// is asked. -l starts the window light
// (`lib/palette/1-palettes/03-light.go`); one running keeps its palette.
func windowVerb(args []string) error {
	light := len(args) > 0 && args[0] == "-l"
	if light {
		args = args[1:]
	}
	if len(args) > 1 {
		return errors.New("usage: fr -w [-l] [thing]")
	}
	thing := "."
	if len(args) == 1 {
		thing = args[0]
	}
	if c, err := net.Dial("unix", state.Socket()); err == nil {
		c.Close()
		outside("wmctrl", "-x", "-a", "window.window").Run()
		return outside("click", thing).Run()
	}
	if os.Getenv("DISPLAY") == "" { // the window would end unheard
		return errors.New("no display for a window")
	}
	if err := outside("c", thing).Run(); err != nil {
		return err
	}
	dir := thing
	if fi, err := os.Stat(thing); err != nil || !fi.IsDir() {
		dir = filepath.Dir(thing)
	}
	return launch(dir, light)
}
