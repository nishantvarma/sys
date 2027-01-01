// folder is that of the program in the foreground of p's pty, or the desk's.
func (s *host) folder(p *program) string {
	if g, err := vt.Foreground(p.pty); err == nil {
		at, err := os.Readlink(fmt.Sprintf("/proc/%d/cwd", g))
		if err == nil {
			return at
		}
	}
	return s.dir
}
