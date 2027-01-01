// slid is how many rows back a view is whose mark has its middle at y, on an
// edge high pixels long: thumb the other way.
func slid(kept, rows, y, high int) (back int) {
	from, to := thumb(kept, rows, 0, high)
	at := kept * (y - (to-from)/2) / max(1, from)
	return kept - max(0, min(at, kept))
}
