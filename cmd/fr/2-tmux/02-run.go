func (t *tmux) run(args ...string) (string, error) {
	out, err := exec.Command("tmux", args...).Output()
	if ee, ok := err.(*exec.ExitError); ok {
		why := strings.TrimSpace(string(ee.Stderr))
		return "", fmt.Errorf("tmux %s: %s", args[0], why)
	}
	return strings.TrimSpace(string(out)), err
}
