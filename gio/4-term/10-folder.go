// folder is where a terminal's program runs, the one in the foreground of
// its pty, as tmux finds a pane's (pane_current_path): the folder that
// printed its words; the frame's when it cannot say
func (s *studio) folder(p *pane) string {
	if g, err := vt.Foreground(p.pty); err == nil {
		at, err := os.Readlink(fmt.Sprintf("/proc/%d/cwd", g))
		if err == nil {
			return at
		}
	}
	return s.dir
}
