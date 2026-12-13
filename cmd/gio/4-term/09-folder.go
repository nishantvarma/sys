// folder is the folder of the program in the foreground of p's pty, as tmux
// finds a pane's (pane_current_path), else the frame's.
func (s *studio) folder(p *pane) string {
	if g, err := vt.Foreground(p.pty); err == nil {
		at, err := os.Readlink(fmt.Sprintf("/proc/%d/cwd", g))
		if err == nil {
			return at
		}
	}
	return s.dir
}
