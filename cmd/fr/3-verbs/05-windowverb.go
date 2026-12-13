// windowVerb opens thing in gio's window, as zed opens a file in the zed
// already running: a window that answers on its socket is raised and handed
// thing, as a right click hands a word. With none, cur says thing, and a
// window starts on its folder with the frame's slots on its input, in a
// session of its own, for the caller may end first. Either way thing is
// said to the window's frame, none, outside tmux, so cur is the window's
// from wherever it is asked. -l starts the window light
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
	env := slices.DeleteFunc(os.Environ(), func(v string) bool {
		return strings.HasPrefix(v, "TMUX") ||
			strings.HasPrefix(v, "FR")
	})
	run := func(name string, args ...string) *exec.Cmd {
		c := exec.Command(name, args...)
		c.Env, c.Stderr = append(env, "FR_WINDOW=none"), os.Stderr
		return c
	}
	if c, err := net.Dial("unix", state.Socket()); err == nil {
		c.Close()
		run("wmctrl", "-a", "fr (gio)").Run()
		return run("click", thing).Run()
	}
	if os.Getenv("DISPLAY") == "" { // the window would end unheard
		return errors.New("no display for a window")
	}
	if err := run("c", thing).Run(); err != nil {
		return err
	}
	dir := thing
	if fi, err := os.Stat(thing); err != nil || !fi.IsDir() {
		dir = filepath.Dir(thing)
	}
	f, err := load(nil)
	if err != nil {
		return err
	}
	var slots bytes.Buffer
	err = json.NewEncoder(&slots).Encode(placedOf(f.slots, f.panel,
		f.face()))
	if err != nil {
		return err
	}
	// a pipe, not a reader: fr ends once the window starts, and a
	// copy made in fr would end with it
	in, out, err := os.Pipe()
	if err != nil {
		return err
	}
	w := run("window", dir)
	if light {
		w.Env = append(w.Env, "SYS_PALETTE=light")
	}
	w.Stdin, w.Stderr = in, nil
	w.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	err = w.Start()
	in.Close()
	if err == nil {
		_, err = out.Write(slots.Bytes())
	}
	out.Close()
	return err
}
