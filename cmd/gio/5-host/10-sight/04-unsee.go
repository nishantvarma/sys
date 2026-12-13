// unsee says which programs' tabs are out of sight, each by its process, in
// the window's file of kind unseen, once that changes, so that they hear
// nothing till they are shown (`lib/watch/1-watcher/06-unseen.go`).
func (s *fr) unsee() {
	var out []string
	for _, sl := range leaves(s.frame) {
		for _, p := range s.tabs[sl.Name] {
			if p.out != nil && !s.seen(p) {
				pid := strconv.Itoa(p.cmd.Process.Pid)
				out = append(out, pid)
			}
		}
	}
	if line := strings.Join(out, " "); line != s.unseen {
		s.unseen = line
		state.Write(state.Path("unseen", "none"), line)
	}
}
