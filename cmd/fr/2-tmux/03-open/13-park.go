// park starts the tabs after each slot's first out of sight (window.park), and
// draws the tab lines, a panel's for one tab too, for its +.
func (o *opening) park() error {
	for _, s := range leaves(o.slots) {
		for _, tb := range s.tabs[1:] {
			var run, env []string
			if tb.cmd != "" {
				run, env = []string{tb.cmd}, told(s, o.win)
			}
			if _, err := o.win.park(o.dir, s.name, tb.name, run,
				env); err != nil {
				return err
			}
		}
		if s == o.panel || len(s.tabs) > 1 {
			if err := o.win.bars(s.name); err != nil {
				return err
			}
		}
	}
	return o.win.unsee() // none yet, whatever a window of old said
}
