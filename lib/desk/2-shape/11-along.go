// along is where p begins and how long it is, the way that op puts parts: from
// left to right, or with / from the top down.
func (p *Place) along(op string) (at, size *int) {
	if op == "/" {
		return &p.Y, &p.H
	}
	return &p.X, &p.W
}
