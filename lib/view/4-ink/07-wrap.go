// wrap breaks the line at its blanks into lines n columns wide. Each after the
// first starts with the first's edge, then blanks to column hang. A blank
// before hang is no place to break, and a word wider than a line is broken
// where the line ends.
func (k *ink) wrap(n, hang int, bg string) []*ink {
	if k.w <= n || len(k.runs) == 0 {
		return []*ink{k}
	}
	var cells []Run // a rune each, in its run's look
	for _, r := range k.runs {
		for _, c := range r.Text {
			one := r
			one.Text = string(c)
			cells = append(cells, one)
		}
	}
	edge := cells[0]
	out, line, i := []*ink{}, &ink{}, 0
	for i < len(cells) {
		j, cut := i, -1
		for x := line.w; j < len(cells); j++ {
			c := tty.Width(cells[j].Text)
			if x+c > n {
				break
			}
			if cells[j].Text == " " && x > hang {
				cut = j
			}
			x += c
		}
		if j < len(cells) && cut > i {
			j = cut
		}
		j = max(j, i+1) // a line takes a rune at the least
		for _, c := range cells[i:j] {
			line.put(c)
		}
		out = append(out, line)
		for i = j; i < len(cells) && cells[i].Text == " "; i++ {
		}
		line = &ink{}
		line.put(edge)
		line.pad(hang, bg)
	}
	return out
}
