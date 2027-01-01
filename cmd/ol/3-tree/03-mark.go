// mark puts the cursor on row while the tree holds it, else on the part at the
// address at, or the nearest above it: the part of that file starting last at
// or above the line, a file's own row above its first, whatever order the
// reader put the parts in (Go's puts a method under its type). Of several that
// start on one line, a func and its comment say, it is the outermost. It
// lights what the lens's acts would take there, as its scope says, clears
// every other part's cursor and light, and says whether the light moved, which
// the cursor alone does not carry (tree).
func mark(n *tree.Node, at, row string,
	scope func(t *tree.Node, id string) *tree.Node) bool {
	path, line := tree.Address(at)
	var cur, moved, was *tree.Node // was: the part lit before
	best := -1
	every(n.Kids, func(k *tree.Node) {
		if k.Sel && was == nil {
			was = k
		}
		k.Cur, k.Sel = false, false
		if k.ID == row && moved == nil {
			moved = k
		}
		if p, l := tree.Address(k.ID); p == path && l <= line &&
			l > best {
			cur, best = k, l
		}
	})
	if cur = cmp.Or(moved, cur); cur == nil {
		return was != nil
	}
	cur.Cur = true
	var lit *tree.Node
	if scope != nil {
		lit = scope(n, cur.ID)
	}
	return lit != was
}
