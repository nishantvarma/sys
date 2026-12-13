// closetab hangs up the program of the tab in a slot's place, as l close asks
// (tabs.Turn). The tab goes when the program ends (drop).
func (s *studio) closetab(slot string) {
	p := s.panes[slot]
	if p == nil || p.gone || p.cmd == nil {
		return
	}
	p.cmd.Process.Signal(syscall.SIGHUP)
}
