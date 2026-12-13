// open lays the frame out in dir, in a new tmux window or, given here, a
// shell alone in its window, around that pane. The window-layout-changed
// hook is emptied, for `tmux/conf:/window-layout-changed/` would lay the
// window out again as panes come and go, undoing the frame. A pane's @slot
// is how the verbs find it (`doc/design/mouse.md`). Tabs and the panel stay
// dead when their program ends, so closeVerb can show the next tab. @fr
// names the window for programs in other windows.
func (f *frame) open(dir, here string) error {
	t := &tmux{}
	top, err := here, error(nil)
	if top == "" {
		top, err = t.run("new-window", "-P", "-F", "#{pane_id}", "-c",
			dir, "-n", "fr")
		if err != nil {
			return err
		}
	}
	win, err := t.run("display", "-p", "-t", top, "#{window_id}")
	if err != nil {
		return err
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	end := fmt.Sprintf("run-shell -b \"'%s' close %s #{hook_pane}\"",
		self, win)
	for _, h := range hooks(end) {
		if _, err := t.run("set-hook", "-w", "-t", win, h[0],
			h[1]); err != nil {
			return err
		}
	}
	panes := map[*slot]string{}
	if err := t.carve(top, f.slots, false, dir, panes); err != nil {
		return err
	}
	first := leaves(f.slots)[0]
	var cmds [][]string
	if here != "" {
		// carve leaves the shell that was here in the first slot: it
		// trades places with the pane made for the frame's shell
		if sh := f.panel; sh != first {
			cmds = append(cmds, []string{"swap-pane", "-d", "-s",
				here, "-t", panes[sh]})
			panes[first], panes[sh] = panes[sh], here
		}
		cmds = append(cmds, []string{"set", "-w", "-t", win,
			"@fr-here", here})
	}
	var tabbed []*slot
	for _, s := range leaves(f.slots) {
		if s.cmd != "" {
			run := []string{"respawn-pane", "-k", "-t", panes[s]}
			for _, e := range told(s.name, win, s.cmd) {
				run = append(run, "-e", e)
			}
			cmds = append(cmds, append(run, "-c", dir, s.cmd))
		}
		for _, o := range [][2]string{{"@slot", s.name},
			{"@tab", s.tabs[0].name}, {"@frame", win}} {
			cmds = append(cmds, []string{"set", "-p", "-t",
				panes[s], o[0], o[1]})
		}
		if len(s.tabs) > 1 {
			tabbed = append(tabbed, s)
		}
		if len(s.tabs) > 1 || s == f.panel {
			cmds = append(cmds, []string{"set", "-p", "-t",
				panes[s], "remain-on-exit", "on"})
		}
	}
	for _, o := range borders {
		cmds = append(cmds, []string{"set", "-w", "-t", win, o,
			"fg=" + palette.Rule})
	}
	if f.panel != nil {
		cmds = append(cmds, []string{"set", "-w", "-t", win,
			"@fr-panel", f.panel.name})
	}
	eye := first
	if fc := f.face(); fc != nil {
		eye = fc
		cmds = append(cmds, []string{"set", "-w", "-t", win,
			"@fr-face", panes[fc]})
	}
	cmds = append(cmds,
		[]string{"set", "-w", "-t", win, "@fr-frame", f.note},
		[]string{"set", "-g", "@fr", win},
		[]string{"select-pane", "-t", panes[eye]})
	for _, c := range cmds {
		if _, err := t.run(c...); err != nil {
			return err
		}
	}
	for _, s := range tabbed {
		for _, tb := range s.tabs[1:] {
			var run []string
			if tb.cmd != "" {
				run = []string{tb.cmd}
			}
			if _, err := t.park(win, dir, s.name, tb.name, run,
				told(s.name, win, tb.cmd)); err != nil {
				return err
			}
		}
		if err := t.bars(win, s.name); err != nil {
			return err
		}
	}
	if f.panel != nil && len(f.panel.tabs) < 2 {
		return t.bars(win, f.panel.name) // the panel's, for its +
	}
	return t.unsee(win) // none yet, whatever a window of old said
}
