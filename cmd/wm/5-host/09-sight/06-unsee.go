// unsee says which programs that draw a view are out of sight, each by its
// process, in the window's file of kind unseen, once that changes, so that
// they hear nothing till they are shown (`lib/watch/1-watcher/05-unseen.go`).
func (s *host) unsee() {
	var out []string
	for _, p := range s.programs {
		if p.cons != nil && !s.seen(p) {
			out = append(out, strconv.Itoa(p.cmd.Process.Pid))
		}
	}
	slices.Sort(out)
	if line := strings.Join(out, " "); line != s.unseen {
		s.unseen = line
		state.Write(state.Path("unseen", "none"), line)
	}
}
