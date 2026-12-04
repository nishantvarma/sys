// strips is a pane as the window draws it, a strip a row: a terminal's
// screen, a text's lines (source), or what its view lays out (list);
// none before its program draws
func (p *pane) strips() []*strip {
	switch {
	case p.term != nil:
		return screen(p.term)
	case p.isText():
		return p.source()
	case p.tree != nil:
		return p.list()
	}
	return nil
}
