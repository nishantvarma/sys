// factsAt is the column the facts stand at, w wide: past the longest name that
// has facts, so no name is cut while there is room, and from saidAt at the
// least, so facts line up; left enough for them to fit, the names then cut. An
// outline's stand at its right. It is 0 when the view is too narrow for a name
// and its facts, and shows the names alone.
func (v *Term) factsAt(rows []*outline.Node, w int) int {
	wide, said := 0, 0
	for _, n := range rows {
		if s := v.facts(n); s != "" {
			shown := printable(n.Text) + lookOf(n.Kind).Mark
			wide = max(wide, tty.Width(shown))
			said = max(said, min(tty.Width(s), saidW))
		}
	}
	at := min(max(saidAt, margin+wide+2), w-1-said)
	if v.isOutline() {
		at = w - 1 - said
	}
	if at < margin+nameMin+2 {
		return 0
	}
	return at
}
