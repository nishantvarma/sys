// running is the program in the foreground of a pane's pty, by its
// name, as tmux says a pane's (pane_current_command): a shell, or what
// it runs; none where it cannot be said
func (p *pane) running() string {
	g, err := vt.Foreground(p.pty)
	if err != nil {
		return ""
	}
	name, _ := os.ReadFile(fmt.Sprintf("/proc/%d/comm", g))
	return strings.TrimSpace(string(name))
}
