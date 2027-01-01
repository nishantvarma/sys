// eye tells a program whether it has the eye. fm says its row to cur only
// while it has it, and a terminal tells a program that asked (vt.Focus).
func (p *program) eye(has bool) {
	switch {
	case p.gone:
	case p.term != nil:
		p.term.Focus(has)
	case p.out != nil:
		name := tty.KBlur
		if has {
			name = tty.KFocus
		}
		p.key(tree.Key{Name: name})
	}
}
