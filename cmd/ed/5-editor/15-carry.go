// carry moves whole lines dl down, or up for a negative dl, as far as the
// buffer allows. The block keeps its height and stays whole lines.
func (e *editor) carry(dl int) {
	a, c := e.rng()
	dl = max(-a.line, min(dl, e.b.last()-c.line))
	e.selectLines(a.line+dl, c.line+dl)
}
