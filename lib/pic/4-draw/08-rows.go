func (p *page) rows() []string {
	var rows []string
	for y := range p.h {
		var row strings.Builder
		for x := range p.w {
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
