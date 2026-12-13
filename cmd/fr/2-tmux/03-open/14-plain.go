// plain undoes open: what it set on the window and its panes, and @fr
// when it names this window.
func (w window) plain() {
	for _, h := range hooks("") {
		tmux("set-hook", "-wu", "-t", w.id, h[0])
	}
	for _, o := range append(borders, "pane-border-status",
		"pane-border-format") {
		tmux("set", "-wu", "-t", w.id, o)
	}
	panes, _ := tmux("list-panes", "-t", w.id, "-F", "#{pane_id}")
	for _, p := range strings.Fields(panes) {
		for _, o := range []string{"@slot", "@tab", "@frame", "@bar",
			"@before", "@talks", "remain-on-exit"} {
			tmux("set", "-pu", "-t", p, o)
		}
	}
	opts, _ := tmux("show", "-w", "-t", w.id)
	for _, l := range strings.Split(opts, NL) {
		if name, _, _ := strings.Cut(l, " "); strings.HasPrefix(name,
			"@fr") {
			tmux("set", "-wu", "-t", w.id, name)
		}
	}
	if g, _ := tmux("show", "-gqv", "@fr"); g == w.id {
		tmux("set", "-gu", "@fr")
	}
}
