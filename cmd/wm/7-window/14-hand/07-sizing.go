// sizing is how the pointer looks on edges: from side to side, up and down, or
// both at a corner.
func sizing(edges []desk.Edge) win.Shape {
	switch {
	case len(edges) > 1:
		return win.Both
	case edges[0].Op == "/":
		return win.High
	}
	return win.Wide
}
