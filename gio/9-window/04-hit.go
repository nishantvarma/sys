// hit is where a pane was drawn last, and the cells it was drawn in, a
// column's width and a row's height
type hit struct {
	area  image.Rectangle
	p     *pane
	cw, h int
}
