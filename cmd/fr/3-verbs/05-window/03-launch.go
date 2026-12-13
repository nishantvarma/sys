// launch starts the window on dir with the frame's slots on its input, in a
// session of its own, for the caller may end first.
func launch(dir string, light bool) error {
	f, err := load(nil)
	if err != nil {
		return err
	}
	// a pipe, not a reader: fr ends once the window starts, and a
	// copy made in fr would end with it
	in, out, err := os.Pipe()
	if err != nil {
		return err
	}
	defer out.Close()
	w := outside("window", dir)
	if light {
		w.Env = append(w.Env, "SYS_PALETTE=light")
	}
	w.Stdin, w.Stderr = in, nil
	w.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	err = w.Start()
	in.Close()
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(f.rooms(f.slots))
}
