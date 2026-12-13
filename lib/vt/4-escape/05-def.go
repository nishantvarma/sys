// def is a sequence's number v, or d when v was left out, st's DEFAULT.
func def(v, d int) int {
	if v == 0 {
		return d
	}
	return v
}
