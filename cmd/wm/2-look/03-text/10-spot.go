// spot is the id of the line and the rune, counted from 1, that cell x, y of a
// text shows, from its corner; "" off the lines. A cell past the line's end
// gives the rune after its last.
func (p *program) spot(x, y int) (string, int) {
	i, r := p.lineAt(x, y)
	if i < 0 {
		return "", 0
	}
	return tree.At(p.tree.ID, i+1), r
}
