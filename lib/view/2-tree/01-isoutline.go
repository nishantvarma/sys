// An outline is a tree the view lays out as rows that fold, as the page folds
// its nodes (~/src/shelf/page.html, keys). A part shows three ways: folded,
// its row alone; unfolded, the rows of the parts under it, its lead beside it
// on the cursor's row; whole, all it holds, each leaf set (leaf). A leaf shows
// two ways: its row, and whole, its own text set under it. Every part starts
// unfolded and whole; → and ← show one part more and less (fold), and a fold
// that hides the program's cursor is undone (reveal).

func (v *Term) isOutline() bool {
	return v.last != nil && v.last.Kind == "outline"
}
