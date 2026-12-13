// head is the top line: where the cursor is (where), a label taking at most
// half of it.
func (v *Term) head(w int) line {
	n := v.where()
	path, at := outline.Address(n.ID)
	label := ""
	if at > 0 {
		label, _, _ = strings.Cut(name(n), "  ")
		k := (&ink{}).add(label, "", "", false).clip(w / 2)
		label = k.runs[0].Text
	}
	return v.headed(path, n.ID, label, w)
}
