// row is names in a row, from letter x on, a blank at either side of each, and
// of them as many as end before letter end does.
func row(names []*Spot, x, end int) (out []Word) {
	for _, n := range names {
		w := tty.Width(n.Line.Name) + 2
		if x+w > end {
			break
		}
		out = append(out, Word{n, n.Line.Name, x + 1})
		x += w
	}
	return out
}
