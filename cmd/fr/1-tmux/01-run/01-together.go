// together runs tmux commands as one, so that the screen is drawn once for all
// of them, and returns what they print. It hides PATH from tmux, or a terminal
// that tmux opens would get the asking script's tools, and not its server's.
func together(do ...[]string) (string, error) {
	var args []string
	for _, words := range do {
		if args != nil {
			args = append(args, ";")
		}
		for _, w := range words {
			// a word that ends in ; would end the command
			if in, ok := strings.CutSuffix(w, ";"); ok {
				w = in + `\;`
			}
			args = append(args, w)
		}
	}
	c := exec.Command("tmux", args...)
	c.Env = slices.DeleteFunc(os.Environ(), func(v string) bool {
		return strings.HasPrefix(v, "PATH=")
	})
	out, err := c.Output()
	if ee, ok := err.(*exec.ExitError); ok {
		why := strings.TrimSpace(string(ee.Stderr))
		return "", fmt.Errorf("tmux %s: %s", args[0], why)
	}
	return strings.TrimRight(string(out), NL), err
}
