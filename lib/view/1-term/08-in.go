// In puts the view in a region of the terminal: w by h, its top left at column
// x and row y, from 0.
func (v *Term) In(x, y, w, h int) {
	v.region, v.x, v.y, v.w, v.h = true, x, y, w, h
}
