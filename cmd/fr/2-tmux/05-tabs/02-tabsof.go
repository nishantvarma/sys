// tabsOf lists a slot's tabs, wherever they wait, in the order their panes
// were made. A tab that ended out of sight is killed as it is found.
func (w window) tabsOf(slot string) ([]tabPane, error) {
	out, err := w.panes("#{==:#{@slot},"+slot+"}", "#{pane_id}"+
		" #{pane_dead} #{==:#{window_id},"+w.id+"} #{pane_active}"+
		" #{?@talks,1,0} #{?@before,#{@before},-} #{@tab}"+
		" #{pane_current_command}#{?@label, ## #{@label},}")
	if err != nil {
		return nil, err
	}
	var tps []tabPane
	for _, l := range strings.Split(out, NL) {
		// what runs, which may be none, may be trimmed off
		f := append(strings.SplitN(l, " ", 8), "")
		if len(f) < 8 {
			continue
		}
		run, label, _ := strings.Cut(f[7], " # ")
		tp := tabPane{slot: slot, pane: f[0], before: f[5],
			dead: f[1] == "1",
			Tab: tabs.Tab{Name: f[6], Label: label, Run: run,
				Talks: f[4] == "1", Sight: f[2] == "1",
				Eye: f[2] == "1" && f[3] == "1"}}
		if tp.dead && !tp.Sight {
			tmux("kill-pane", "-t", tp.pane)
			continue
		}
		tps = append(tps, tp)
	}
	slices.SortFunc(tps, func(a, b tabPane) int {
		return paneNumber(a.pane) - paneNumber(b.pane)
	})
	return tps, nil
}
