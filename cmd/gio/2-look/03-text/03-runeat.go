// runeAt is the index of the cursor's rune in line i; column is the column
// where it shows.
func (p *pane) runeAt(i int) int {
	n := 0
	for _, r := range p.rows[i].Runs {
		if r.Cur {
			break
		}
		n += len([]rune(r.Text))
	}
	return n
}
