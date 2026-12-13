// target is the fr window a verb is for: the caller's own if fr
// laid it out, else the last one laid out, so a program in any window
// reaches it.
func target() (string, error) {
	t := &tmux{}
	if w, _ := state.Pane(); w != "none" {
		f, err := t.run("show", "-wqv", "-t", w, "@fr-frame")
		if err != nil {
			return "", err
		}
		if f != "" {
			return w, nil
		}
	}
	w, err := t.run("show", "-gqv", "@fr")
	switch {
	case err != nil:
		return "", err
	case w == "":
		return "", errors.New("no fr window yet; run fr")
	}
	// tmux answers a window gone with an error, or with nothing
	if id, err := t.run("display", "-p", "-t", w,
		"#{window_id}"); err != nil || id != w {
		return "", fmt.Errorf("fr window %s is gone; run fr",
			w)
	}
	return w, nil
}
