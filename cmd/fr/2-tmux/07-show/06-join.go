// join puts each tab of ps that is not in sight, in, after the one before it
// on the tab line, tps, or with none before it at the front, taking half its
// room.
func (w window) join(tps, ps []tabPane, in []string) error {
	to := []string{"-b", "-t", in[0]}
	for _, tp := range tps {
		if tabAt(ps, tp.pane) < 0 {
			continue
		}
		if !slices.Contains(in, tp.pane) {
			args := append([]string{"join-pane", "-d",
				w.way(tp.slot), "-s", tp.pane}, to...)
			if _, err := tmux(args...); err != nil {
				return err
			}
		}
		to = []string{"-t", tp.pane}
	}
	return nil
}
