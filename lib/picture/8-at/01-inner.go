// inner is the innermost of b and the boxes in it that holds the cell at
// x, y; nil when b does not hold it.
func (b *box) inner(x, y int) *box {
	if x < b.x || x >= b.x+b.w || y < b.y || y >= b.y+b.h {
		return nil
	}
	for _, k := range b.kids {
		if in := k.inner(x, y); in != nil {
			return in
		}
	}
	return b
}
