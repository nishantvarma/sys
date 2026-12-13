// termclicked is what a right or a middle press at cell at of terminal t
// names, at.Y as vt.Line counts it: the cells mark covers when the press falls
// in them (marks), as acme's buttons take a selection, else the word there.
func termclicked(t *vt.Term, mark []image.Point, at image.Point) string {
	cols, _ := t.Size()
	if from, to := span(mark, at.Y, cols); from <= at.X && at.X < to {
		return marks(t, mark)
	}
	return termword(t.Line(at.Y), at.X)
}
