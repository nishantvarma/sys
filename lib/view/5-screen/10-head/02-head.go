// head is the top line: where the cursor is (where), a label taking at most
// half of it, and at its right what the program has beside its tree (aside).
func (v *Term) head(w int) line {
	side := v.aside(w / 2)
	w -= side.ink.w
	n := v.where()
	path, at := outline.Address(n.ID)
	label := ""
	if at > 0 {
		label, _, _ = strings.Cut(name(n), "  ")
		k := (&ink{}).add(label, "", "", false).clip(w / 2)
		label = k.runs[0].Text
	}
	l := v.headed(path, n.ID, label, w)
	for _, s := range side.spots {
		l.spots = append(l.spots, spot{x: w + s.x, key: s.key})
	}
	l.ink.runs = append(l.ink.runs, side.ink.runs...)
	l.ink.w += side.ink.w
	return l
}
