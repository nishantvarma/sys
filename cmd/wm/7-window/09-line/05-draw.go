// draw draws a cursor of shape c on the cell at r. A block is no drawing of
// its own, but the cell in other colours (line).
func (c shape) draw(on *image.RGBA, r image.Rectangle) {
	ink := hex(look.Fore)
	switch c {
	case beam:
		r.Max.X = r.Min.X + 2
		fill(on, r, ink)
	case under:
		r.Min.Y = r.Max.Y - 2
		fill(on, r, ink)
	case hollow:
		box(on, r, ink)
	}
}
