// running is the name of the program in the foreground of a pane's pty, as
// tmux's pane_current_command; "" when it cannot be found.
func (p *pane) running() string {
	g, err := vt.Foreground(p.pty)
	if err != nil {
		return ""
	}
	name, _ := os.ReadFile(fmt.Sprintf("/proc/%d/comm", g))
	return strings.TrimSpace(string(name))
}
