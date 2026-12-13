// cell is the column and the row of a place in the chart, along it and across,
// and makes the page hold it.
func (p *page) cell(along, across int) [2]int {
	at := [2]int{across, along}
	if p.right {
		at = [2]int{along, across}
	}
	p.w, p.h = max(p.w, at[0]+1), max(p.h, at[1]+1)
	return at
}
