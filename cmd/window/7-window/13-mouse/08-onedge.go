// onEdge is whether the pointer, with nothing held, is on the last column of
// terminal p, where the mark of its view stands (wide), and p has rows to go
// back to. The column is the window's even where a program took the mouse, as
// tmux's bar is tmux's.
func (v *window) onEdge(p *pane) bool {
	q, x, _ := v.under(v.at)
	return v.held == nil && q == p && x >= p.cols-1 && p.term.Above() > 0
}
