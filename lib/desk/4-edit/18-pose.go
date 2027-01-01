// pose shows a group in a shape, and the names there that this says.
func (d *Desk) pose(g *Spot, p *Part) error {
	for _, l := range g.Line.List() {
		if l.Mark == "+" || slices.ContainsFunc(p.words(),
			func(w *Part) bool { return w.Word == l.Name }) {
			l.Mark = ""
		}
	}
	d.reshape(g.Line, p.String())
	return d.show(g, false)
}
