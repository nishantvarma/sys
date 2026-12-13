// closetab hangs up the program of a slot's tab, as X asks
// (tabs.Turn). The tab goes when the program ends (drop).
func (s *fr) closetab(slot string, tab int) {
	p := s.tabs[slot][tab]
	if p.gone || p.cmd == nil {
		return
	}
	p.cmd.Process.Signal(syscall.SIGHUP)
}
