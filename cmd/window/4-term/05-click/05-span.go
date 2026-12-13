// span is the columns, from and to the first past them, that mark covers on
// line y of a terminal cols wide, y as vt.Line counts it: the cells from a
// drag's first to its last, in reading order, as st and tmux mark text. A mark
// of one cell, a press not yet dragged, covers none, nor does a line off it.
func span(mark []image.Point, y, cols int) (from, to int) {
	if len(mark) < 2 {
		return 0, 0
	}
	a, b := mark[0], mark[1]
	if b.Y < a.Y || b.Y == a.Y && b.X < a.X {
		a, b = b, a
	}
	if y < a.Y || y > b.Y {
		return 0, 0
	}
	from, to = 0, cols
	if y == a.Y {
		from = a.X
	}
	if y == b.Y {
		to = b.X + 1
	}
	return from, to
}
