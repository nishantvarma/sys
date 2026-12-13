// thumb is where a mark of the view stands on an edge high pixels long: rows
// of the terminal's kept and rows, back from the last, and never too small to
// see.
func thumb(kept, rows, back, high int) (from, to int) {
	all := kept + rows
	size := max(high*rows/all, 8)
	from = (high - size) * (kept - back) / max(1, kept)
	return from, from + size
}
