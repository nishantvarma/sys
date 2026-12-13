// layout arranges slots as `doc/design/fr.md` has them: the first shell is
// the panel, across the bottom at 38%, and the rest are a golden spiral above.
// It returns the tree every host carves, and the panel, nil without a
// shell.
func layout(slots []*slot) ([]*slot, *slot) {
	var rest []*slot
	var panel *slot
	for _, s := range slots {
		if panel == nil && s.cmd == "" {
			panel = s
			continue
		}
		rest = append(rest, s)
	}
	var above *slot
	switch {
	case len(rest) == 0:
		return slots, panel
	case len(rest) == 1:
		above = rest[0]
	default:
		above = &slot{kids: spiral(rest, true)}
	}
	if panel == nil {
		above.share = 0
		return []*slot{above}, nil
	}
	shared(above, panel)
	return []*slot{above, panel}, panel
}
