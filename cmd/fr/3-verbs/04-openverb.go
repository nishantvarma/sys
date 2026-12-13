// openVerb lays a frame out in the current folder. Run from a shell alone
// in its tmux window, it lays the frame out around that shell, if the
// frame has a panel; else in a new window. Bare and outside tmux it is
// fr -w, for a frame in tmux would open where nobody looks.
func openVerb(args []string) error {
	if len(args) == 0 && os.Getenv("TMUX") == "" {
		return windowVerb(nil)
	}
	if len(args) > 1 {
		return errors.New("usage: fr [frame]")
	}
	f, err := load(args)
	if err != nil {
		return err
	}
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	here := ""
	if p := os.Getenv("TMUX_PANE"); p != "" && f.panel != nil {
		n, err := (&tmux{}).run("display", "-p", "-t", p,
			"#{window_panes}")
		if err == nil && n == "1" {
			here = p
		}
	}
	return f.open(dir, here)
}
