// keep is what has tmux know each pane, and the one before it, by the name
// now, and gone what kills those whose line went.
func (h *host) keep() (do, gone [][]string) {
	runs := h.desk.Runs()
	for _, p := range h.panes {
		switch {
		case p.name == "": // you split it off
		case !slices.ContainsFunc(runs, p.run.Is):
			p.run, p.in = desk.Run{}, ""
			gone = append(gone, []string{"kill-pane", "-t", p.id})
		default:
			do = append(do, set(p.id, "@name", p.run.Path()),
				set(p.id, "@before", p.before))
		}
	}
	return do, gone
}
