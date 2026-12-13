func (t *tmux) only(win, slot, from string) error {
	tps, err := t.tabsOf(win, slot)
	if err != nil {
		return err
	}
	at := place(tps, win, from)
	var rest []string
	for i, tp := range tps {
		if i != at && tp.window == win {
			rest = append(rest, tp.pane)
		}
	}
	if err := t.stow(win, rest); err != nil {
		return err
	}
	return t.bars(win, slot)
}
