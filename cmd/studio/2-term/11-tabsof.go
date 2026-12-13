// tabsOf lists a slot's tabs, wherever they wait, in the order their panes
// were made. A tab that ended out of sight is killed as it is found.
func (t *tmux) tabsOf(win, slot string) ([]tabPane, error) {
	out, err := t.run("list-panes", "-a", "-f",
		"#{&&:#{==:#{@frame},"+win+"},#{==:#{@slot},"+slot+"}}",
		"-F", "#{pane_id} #{window_id} #{pane_dead} #{pane_active}"+
			" #{@tab} #{@before}")
	if err != nil {
		return nil, err
	}
	var tps []tabPane
	for _, l := range strings.Split(out, "\n") {
		f := strings.Fields(l)
		if len(f) < 5 {
			continue
		}
		tp := tabPane{f[0], f[1], f[4], f[2] == "1", f[3] == "1", ""}
		if len(f) > 5 {
			tp.before = f[5]
		}
		if tp.dead && tp.window != win {
			t.run("kill-pane", "-t", tp.pane)
			continue
		}
		tps = append(tps, tp)
	}
	slices.SortFunc(tps, func(a, b tabPane) int {
		return paneNumber(a.pane) - paneNumber(b.pane)
	})
	return tps, nil
}
