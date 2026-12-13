// parts is where the parts of f stand on line y, from a screen's second
// column: a spot each time what a cell names changes (picture.At).
func parts(f *picture.Picture, y, w int) []spot {
	var spots []spot
	last := ""
	for x := 0; x < w; x++ {
		if id := f.At(x-1, y); id != last {
			spots = append(spots, spot{x: x, id: id})
			last = id
		}
	}
	return spots
}
