// fit tells what runs in p its size, in cells, when that changes: a program,
// and the terminal, a shell's or the console behind its view, so what it runs
// starts at the slot's size.
func (p *pane) fit(cols, rows int) {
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
