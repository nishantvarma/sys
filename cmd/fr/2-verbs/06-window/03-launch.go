// launch starts the window on dir, in a session that outlives the caller.
func launch(dir string, light bool) error {
	w := outside("wm", dir)
	if light {
		w.Env = append(w.Env, "SYS_LOOK=light")
	}
	w.Stderr = nil
	w.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return w.Start()
}
