// differ is where two texts, was and now, are not the same: lines lo to hi of
// was, hi not among them, and out, the lines of now in their place.
func differ(was, now []string) (lo, hi int, out []string) {
	n, same := min(len(was), len(now)), 0 // same: those alike at the end
	for lo < n && was[lo] == now[lo] {
		lo++
	}
	for same < n-lo && was[len(was)-1-same] == now[len(now)-1-same] {
		same++
	}
	return lo, len(was) - same, now[lo : len(now)-same]
}
