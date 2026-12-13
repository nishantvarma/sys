// closeTab hangs up the program of tab p, as X asks (tabs.Turn). The tab goes
// when the program ends (drop).
func (s *fr) closeTab(p *pane) {
	if p.gone || p.cmd == nil {
		return
	}
	p.cmd.Process.Signal(syscall.SIGHUP)
}
