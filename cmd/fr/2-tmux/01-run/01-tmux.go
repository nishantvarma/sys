// tmux runs a tmux command, and returns what it prints. It hides PATH from it,
// or a terminal that tmux opens would get the asking script's tools, and not
// its frame's.
func tmux(args ...string) (string, error) {
	c := exec.Command("tmux", args...)
	c.Env = slices.DeleteFunc(os.Environ(), func(v string) bool {
		return strings.HasPrefix(v, "PATH=")
	})
	out, err := c.Output()
	if ee, ok := err.(*exec.ExitError); ok {
		why := strings.TrimSpace(string(ee.Stderr))
		return "", fmt.Errorf("tmux %s: %s", args[0], why)
	}
	return strings.TrimSpace(string(out)), err
}
