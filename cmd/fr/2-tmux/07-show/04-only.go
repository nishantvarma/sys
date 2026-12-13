// only shows tabs ps, all of one slot, and no others of it, as its tab line
// has them. With none of them in sight, the first takes the slot's place
// (put), or is the hidden panel's first back (unhide). The eye stays if its
// tab is one of them, else the first has it.
func (w window) only(ps ...tabPane) error {
	first := ps[0]
	tps, err := w.tabsOf(first.slot)
	if err != nil {
		return err
	}
	var in, rest []string // the panes in sight, those of ps and the others
	eyed := false         // whether the eye is on one of the others
	for _, tp := range tps {
		switch {
		case !tp.Sight:
		case tabAt(ps, tp.pane) >= 0:
			in = append(in, tp.pane)
		case tp.Eye:
			eyed = true
			rest = append([]string{tp.pane}, rest...)
		default:
			rest = append(rest, tp.pane)
		}
	}
	switch {
	case len(in) > 0:
	case len(rest) == 0:
		in, err = []string{first.pane}, w.unhide(first)
	default:
		in, err = []string{first.pane}, put(first, rest[0])
		rest = rest[1:]
	}
	if err == nil {
		err = w.stow(rest)
	}
	if err == nil {
		err = w.join(tps, ps, in)
	}
	if err == nil && eyed {
		_, err = tmux("select-pane", "-Z", "-t", first.pane)
	}
	if err != nil {
		return err
	}
	return w.bars(first.slot)
}
