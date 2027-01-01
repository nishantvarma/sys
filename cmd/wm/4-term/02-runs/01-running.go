// running is the name of the program in the foreground of p's pty, or "".
func (p *program) running() string {
	g, err := vt.Foreground(p.pty)
	if err != nil {
		return ""
	}
	name, _ := os.ReadFile(fmt.Sprintf("/proc/%d/comm", g))
	return strings.TrimSpace(string(name))
}
