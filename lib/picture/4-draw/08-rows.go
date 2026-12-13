func (p *page) rows() []string {
	var rows []string
	for y := 0; y < p.h; y++ {
		var row strings.Builder
		for x := 0; x < p.w; x++ {
			at := [2]int{x, y}
			r, ok := p.runes[at]
			if !ok {
				r = joined[p.lines[at]]
			}
			row.WriteRune(r)
		}
		rows = append(rows, strings.TrimRight(row.String(), " "))
	}
	return rows
}
