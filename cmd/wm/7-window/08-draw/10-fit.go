// fit tells what runs its size, in cells, when that changes: the program of a
// view, and the terminal, its own or the console behind it, so that what runs
// there next starts at that size.
func (p *program) fit(cols, rows int) {
	if cols == p.cols && rows == p.high {
		return
	}
	p.cols, p.high = cols, rows
	t := p.term
	if t == nil {
		p.v.In(cols, rows)
		p.size(cols, rows)
		t = p.cons
	}
	if t != nil {
		t.Resize(cols, rows)
		vt.Setsize(p.pty, cols, rows)
	}
}
