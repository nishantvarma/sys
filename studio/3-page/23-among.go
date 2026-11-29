// among is how many of ns, from the first, are of one of kinds.
func among(ns []*outline.Node, kinds ...string) int {
	k := 0
	for k < len(ns) && slices.Contains(kinds, ns[k].Kind) {
		k++
	}
	return k
}
