// took is the row that took the place of the one named id, when a key moved it
// out from under the cursor and the tree was made again, now, from old, as
// magit keeps its cursor: down the way to it (trail), the part of the same
// name at each level, and where that is gone the one in its place, or the
// last. So s on a hunk leaves the cursor on the next, not on the hunk gone to
// staged.
func took(old, now *outline.Node, id string) string {
	was, at := old, now
	for _, n := range trail(old.Kids, id) {
		i := slices.IndexFunc(at.Kids, func(k *outline.Node) bool {
			return k.ID == n.ID
		})
		if i < 0 {
			if len(at.Kids) > 0 {
				i = slices.Index(was.Kids, n)
				at = at.Kids[min(i, len(at.Kids)-1)]
			}
			break
		}
		was, at = n, at.Kids[i]
	}
	return at.ID
}
