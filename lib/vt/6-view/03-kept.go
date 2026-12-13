// Kept is how many rows hist holds, histrows at the most (keep).
func (t *Term) Kept() int {
	return len(t.hist)
}
