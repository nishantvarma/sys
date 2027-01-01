// end ends the desk, by its window (leaves). Where it ends with its first
// group, a terminal of yours in which a program runs stays, in a window of
// your own session, and is a pane like any other then.
func (h *host) end() error {
	var do [][]string
	if len(h.sight()) == 1 { // which cannot be broken off its window
		do = append(do, []string{"split-window", "-d", "-t", h.id,
			"cat"})
	}
	for _, p := range h.panes {
		if h.ends && desk.Terminal(p.run.Text) && !p.dead &&
			p.busy() != "" {
			do = append(do, []string{"set", "-pu", "-t", p.id,
				"remain-on-exit"}, []string{"break-pane", "-d",
				"-s", p.id, "-t", home(h.id)})
		}
	}
	_, err := together(append(do, []string{"kill-window", "-t", h.id})...)
	return err
}
