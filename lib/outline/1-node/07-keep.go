// Keep puts the lines of was that stand, as Stand gives them, back round those
// that n came with.
func Keep(n, was *Node, head, tail int) {
	if head+tail > 0 {
		n.Kids = slices.Concat(was.Kids[:head], n.Kids,
			was.Kids[len(was.Kids)-tail:])
	}
}
