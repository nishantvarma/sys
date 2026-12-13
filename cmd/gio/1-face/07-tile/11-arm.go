// arm is the line from the cell's edge to its middle, wide pixels across: up,
// right, down or left, as i is 0 to 3. It goes on over the lines it meets
// there, side pixels across.
func (b *bitmap) arm(i, wide, side int) image.Rectangle {
	long, across := b.high, b.wide
	if i%2 == 1 {
		long, across = across, long
	}
	from, to := centred(long, side)
	if i == 0 || i == 3 {
		from = 0
	} else {
		to = long
	}
	near, far := centred(across, wide)
	if i%2 == 1 {
		return image.Rect(from, near, to, far)
	}
	return image.Rect(near, from, far, to)
}
