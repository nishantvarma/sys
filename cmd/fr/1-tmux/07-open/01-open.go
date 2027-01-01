// open opens a desk on folder dir, in a new window of your session, which
// comes in sight once all is there. The desk's own session has the window too,
// first (host), and a hook there: as the window goes, however it does, its
// texts go, and what is out of sight with them. The eye is told by a tag's
// colour, and so by no border.
func open(d *desk.Desk, dir string) (id string, err error) {
	at, err := tmux("new-window", "-d", "-t",
		home(deskOf(os.Getenv("TMUX_PANE"))), "-n", "fr", "-P", "-F",
		"#{session_id}:#{window_id}", "-c", dir, "cat")
	if err != nil {
		return "", err
	}
	id = at[strings.Index(at, "@"):]
	name := strings.Trim(back(id), "=:")
	says := func(option, value string) []string {
		return []string{"set", "-w", "-t", id, option, value}
	}
	// a window needs a pane, and a session a window, before there is one
	// of the desk's: the first, called -, has no line, and goes (keep)
	_, err = together(set(id, "@name", "-"),
		[]string{"new-session", "-d", "-s", name, "-c", dir, "cat"},
		[]string{"link-window", "-k", "-s", id, "-t", back(id) + "^"},
		[]string{"set-hook", "-t", back(id), "window-unlinked",
			fmt.Sprintf(leaves, id, name)},
		// or tmux/conf would lay it out as panes come and go
		[]string{"set-hook", "-w", "-t", id, "window-layout-changed",
			""},
		says("pane-border-status", "top"),
		says("pane-border-format", "#[fg=#{?pane_active,"+
			look.Fore+","+look.Soft+"}]#{@tag}"),
		says("pane-border-style", "fg="+look.Quiet),
		says("pane-active-border-style", "fg="+look.Quiet),
		[]string{"set", "-g", "@fr", id})
	err = cmp.Or(err, state.Put(state.Path("shown", id), nil),
		state.Put(state.Path("desk", id), []byte(d.String())))
	if err == nil {
		err = turn(id, func(h *host) error {
			return h.pour(desk.Run{Group: d.List()[0].Name})
		})
	}
	if err != nil {
		tmux("kill-window", "-t", id)
		return "", err
	}
	_, err = tmux("select-window", "-t", at)
	return id, err
}
