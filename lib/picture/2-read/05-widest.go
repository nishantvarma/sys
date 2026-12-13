func widest(lines ...string) int {
	n := 0
	for _, l := range lines {
		n = max(n, runes(l))
	}
	return n
}
