// next is the live tab after tps[at], wrapping; false when none is left.
func next(tps []tabPane, at int) (tabPane, bool) {
	for i := 1; i < len(tps); i++ {
		if n := tps[(at+i)%len(tps)]; !n.dead {
			return n, true
		}
	}
	return tabPane{}, false
}
