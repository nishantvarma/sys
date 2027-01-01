// wide is how wide the mark at terminal p's right edge is, which says where in
// all its rows the view is, 0 for none. While the view is back it is a line of
// 3 pixels. It is a column, for a hand to take, as long as it is held (slide),
// and for half a second after the pointer moved over it (onEdge), as in tmux
// (`tmux/conf:/pane-scrollbars/`), so a pointer left there hides no text.
func (v *window) wide(p *program) int {
	end := v.moved.Add(500 * time.Millisecond)
	switch {
	case v.slides && v.held == p:
		return v.text.cell
	case v.onEdge(p) && time.Now().Before(end):
		v.wake(end)
		return v.text.cell
	case p.term.Back() > 0:
		return 3
	}
	return 0
}
