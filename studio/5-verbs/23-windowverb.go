// windowVerb opens what thing names in gio's window, as zed opens a file
// in the zed already running: a window that answers on its socket is
// raised and handed it, as a right click hands a word (sh/p), and with
// none, cur says it and a window starts on its folder, apart from the
// caller, which may end first. Either way thing is said outside tmux,
// to the window's frame, none, so cur is the window's from wherever it
// is asked: an agent's tmux pane, the dock. -l starts the window light,
// SYS_PALETTE=light for it and its programs (`palette/palette.go`); one
// running keeps the palette it started with.
func windowVerb(args []string) error {
	light := len(args) > 0 && args[0] == "-l"
	if light {
		args = args[1:]
	}
	if len(args) > 1 {
		return errors.New("usage: studio -w [-l] [thing]")
	}
	thing := "."
	if len(args) == 1 {
		thing = args[0]
	}
	env := slices.DeleteFunc(os.Environ(), func(v string) bool {
		return strings.HasPrefix(v, "TMUX") ||
			strings.HasPrefix(v, "STUDIO")
	})
	run := func(name string, args ...string) *exec.Cmd {
		c := exec.Command(name, args...)
		c.Env, c.Stderr = append(env, "STUDIO_WINDOW=none"), os.Stderr
		return c
	}
	if c, err := net.Dial("unix", state.Socket()); err == nil {
		c.Close()
		run("wmctrl", "-a", "studio (gio)").Run()
		return run("p", thing).Run()
	}
	if err := run("c", "-v", "o", thing).Run(); err != nil {
		return err
	}
	dir := thing
	if fi, err := os.Stat(thing); err != nil || !fi.IsDir() {
		dir = filepath.Dir(thing)
	}
	w := run("window", "-studio", dir)
	if light {
		w.Env = append(w.Env, "SYS_PALETTE=light")
	}
	w.Stderr = nil
	w.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return w.Start()
}
