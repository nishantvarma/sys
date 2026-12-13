// branch draws part n on row k, from the margin: two columns in for each part
// it is under, its caret, then the part (part). On the cursor's row its lead
// follows, soft, if it fits before column end.
func (v *Term) branch(k *ink, n *outline.Node, bg string, on bool, end int) {
	k.pad(k.w+2*v.depth(n), bg)
	k.add(caret(len(v.under(n)) > 0, len(holds(n)) > 0), palette.Accent,
		bg, false)
	v.part(k, n, bg, on)
	l := lead(n)
	if l != nil && on && n.Kind != "row" &&
		!slices.Contains(v.under(n), l) && end-k.w-2 >= 20 {
		k.add("  "+printable(l.Text), palette.Soft, bg, false)
	}
}
