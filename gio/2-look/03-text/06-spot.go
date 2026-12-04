// spot is the line and rune a cell of a text shows, x and y in cells
// from the pane's corner: the line's id, and the rune counted from 1, its
// end past the line's end; "" off the lines
func (p *pane) spot(x, y int) (string, int) {
	i, r := p.lineAt(x, y)
	if i < 0 {
		return "", 0
	}
	return p.rows[i].ID, r
}
