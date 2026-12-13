// eye tells a pane's program whether it has the eye. fm says its row to cur
// only while it has the eye, and a terminal tells a program that asked
// (vt.Focus).
func (p *pane) eye(has bool) {
	switch {
	case p.gone:
	case p.term != nil:
		p.term.Focus(has)
	case p.out != nil:
		name := tty.KBlur
		if has {
			name = tty.KFocus
		}
		p.key(outline.Key{Name: name})
	}
}
