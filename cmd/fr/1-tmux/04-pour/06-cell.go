// cell is a place in a layout. The border over a pane is the first row of its
// group, so below the top a cell starts a row lower.
func cell(r desk.Place) string {
	if r.Y > 0 {
		r.Y, r.H = r.Y+1, r.H-1
	}
	return fmt.Sprintf("%s,%d,%d", r.Size(), r.X, r.Y)
}
