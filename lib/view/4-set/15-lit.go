// lit lights a leaf's line: the cursor's gets the accent's ▌ and the bar's
// ground, a selected one the rule's, as paint does. A ground already set, a
// code's panel, stays.
func lit(l line, on bool) line {
	bg := palette.Rule
	if on {
		bg = palette.Bar
	}
	k := &ink{w: l.ink.w}
	for i, r := range l.ink.runs {
		if r.Ground == "" {
			r.Ground = bg
		}
		if i == 0 && on {
			r.Text = "▌"
		}
		k.runs = append(k.runs, r)
	}
	l.ink = k
	return l
}
