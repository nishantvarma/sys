// closetab ends the tab in a slot's place, as l close asks (tabs.Turn):
// its program hung up, as st hangs up its shell, and the next tab takes
// its place as it ends, or those shown with it its room (drop).
func (s *studio) closetab(slot string) {
	p := s.panes[slot]
	if p == nil || p.gone || p.cmd == nil {
		return
	}
	p.cmd.Process.Signal(syscall.SIGHUP)
}
