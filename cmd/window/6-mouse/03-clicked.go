// clicked is what a right or a middle press at cell x, y of a text names: the
// word there, or the selection it falls in (outline.Clicked).
func (p *pane) clicked(x, y int) string {
	i, at := p.lineAt(x, y)
	if i < 0 {
		return ""
	}
	return outline.Clicked(p.tree, i, at)
}
