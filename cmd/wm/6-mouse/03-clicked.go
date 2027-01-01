// clicked is what a right or a middle press at cell x, y of a text names: the
// word there, or the selection it falls in (tree.Clicked).
func (p *program) clicked(x, y int) string {
	i, at := p.lineAt(x, y)
	if i < 0 {
		return ""
	}
	return tree.Clicked(p.tree, i, at)
}
