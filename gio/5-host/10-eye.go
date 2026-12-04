// eye tells what runs in a pane whether it has the eye: fm says its row
// to cur only then, and a terminal tells a program that asked (vt.Focus)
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
		p.key(name, "")
	}
}
