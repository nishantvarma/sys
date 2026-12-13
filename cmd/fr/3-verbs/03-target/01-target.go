// target is the window of the frame a verb is for: the caller's own if fr laid
// it out, else the last one laid out, so a program in any window reaches it.
func target() (window, error) {
	if id, _ := state.Pane(); id != "none" {
		f, err := tmux("show", "-wqv", "-t", id, "@fr-frame")
		if err != nil || f != "" {
			return window{id}, err
		}
	}
	last, err := tmux("show", "-gqv", "@fr")
	switch {
	case err != nil:
		return window{}, err
	case last == "":
		return window{}, errors.New("no fr window yet; run fr")
	}
	// tmux answers a window gone with an error, or with nothing
	if id, err := fact(last, "#{window_id}"); err != nil || id != last {
		return window{}, fmt.Errorf("fr window %s is gone; run fr",
			last)
	}
	return window{last}, nil
}
