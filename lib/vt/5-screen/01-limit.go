// limit is v kept from lo to hi, st's LIMIT.
func limit(v, lo, hi int) int {
	return min(max(v, lo), hi)
}
